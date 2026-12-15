package sim

import "math"

// Trol modu: tribünden eşya yağar, taraftarlar sahaya dalar, futbolcular hile
// yapar. Yalnızca Rules.Crazy açıkken çalışır; kapalıyken maça hiç karışmaz.

// Item tribünden atılan bir eşyadır. Flight saniyede From'dan To'ya uçar,
// sonra bir süre yerde kalır.
type Item struct {
	Kind        ItemKind
	From, To    Vec
	Age, Flight float64
}

// Landed eşyanın yere düştüğünü söyler.
func (i *Item) Landed() bool { return i.Age >= i.Flight }

// At eşyanın yerdeki izdüşümü ve yüksekliğidir.
func (i *Item) At() (ground Vec, height float64) {
	if i.Landed() {
		return i.To, 0
	}
	k := i.Age / i.Flight
	return i.From.Lerp(i.To, k), 4 * itemPeak * k * (1 - k)
}

// RunnerKind sahaya dışarıdan giren kişidir.
type RunnerKind int

const (
	NoRunner RunnerKind = iota
	Invader             // sahaya dalan taraftar
	Guard               // onu kovalayan görevli
	StrayDog            // topu çalan köpek
	StrayCat            // ortalıkta gezen kedi
	runnerKinds
)

// Runner sahada koşan ama futbolcu olmayan kişidir. Saha çizgisinin dışına
// çıkabilir.
type Runner struct {
	Kind   RunnerKind
	Team   Team // hangi tribünden geldiği; o takıma yardım eder
	Pos    Vec
	Vel    Vec
	Caught bool // taraftar: yakalandı, dışarı götürülüyor; köpek: top ağzında

	life, kickCD float64
	target       Vec
}

const (
	maxItems  = 1 // sahada aynı anda tek eşya olur
	FanSlot   = 0
	guardSlot = FanSlot + 1
	DogSlot   = guardSlot + 1
	CatSlot   = DogSlot + 1
	// MaxRunners sahadaki misafir ve görevli yeridir.
	MaxRunners = CatSlot + 1

	standY   = -62.0 // eşyaların atıldığı tribünün yeri
	itemPeak = 85.0
	itemHit  = PlayerR + 13
	litter   = 2.5 // yere düşen eşyanın kalma süresi
	peelTime = 10.0

	trickWait   = 2.5 // iki hile arası
	trickRange  = 85.0
	trickDash   = 400.0
	dodgeTime   = 0.5
	dizzyTime   = 0.9
	foulRange   = 110.0
	foulReach   = 2*PlayerR + 9
	foulDown    = 1.5
	safeTime    = 1.6 // kalkan oyuncu bu süre yeniden düşmez
	hurtTime    = 14.0
	hurtChance  = 0.2
	hurtSpeed   = 0.6
	invaderRun  = 225.0
	guardRun    = 262.0
	runnerReach = 24.0
)

// Craze trol modunun maçtaki durumudur.
type Craze struct {
	Mood    [2]float64 // taraftarların keyfi: -1 öfkeli .. 1 coşkulu
	Items   [maxItems]Item
	Runners [MaxRunners]Runner

	// nextEvent saha boşalınca başlayan beklemedir; eşya, köpek, kedi ve
	// taraftar aynı sırayı paylaşır, hiçbiri ötekinin üstüne gelmez.
	nextEvent float64
	turn      [2]int // köpek, kedi ve taraftar kaçar kez o takımdan çıktı
}

// EventWait başka süre seçilmediğinde, sahadaki eşya ya da davetsiz misafir
// gidince yenisine kadar geçen süredir (sn).
const EventWait = 4

func (m *Match) startCraze() {
	m.Craze = Craze{nextEvent: float64(m.Rules.Wait)}
	m.Ref.nextBusy = 4
}

// clearCraze santrada sahayı temizler; keyif ve sakatlıklar sürer.
func (m *Match) clearCraze() {
	m.Items, m.Runners = [maxItems]Item{}, [MaxRunners]Runner{}
	for i := range m.Players {
		p := &m.Players[i]
		p.Down, p.safe, p.dodge, p.foul, p.trickCD = 0, 0, 0, false, 1
	}
}

// crazyStep trol modunun bir karesidir; oyun sürerken ve gol sevincinde çalışır.
func (m *Match) crazyStep() {
	for t := range m.Mood { // keyif zamanla skora göre yatışır
		lead := clamp(float64(m.Score[t]-m.Score[1-t])*0.25, -0.6, 0.6)
		m.Mood[t] += (lead - m.Mood[t]) * 0.12 * DT
	}
	for i := range m.Players {
		p := &m.Players[i]
		for _, t := range []*float64{&p.Down, &p.Hurt, &p.safe, &p.dodge, &p.trickCD} {
			*t = max(0, *t-DT)
		}
		p.foul = p.foul && p.Lunge > 0
	}
	m.stepEvents()
	m.stepItems()
	m.stepRunners()
	m.stepPets()
	if m.Phase == Playing {
		m.stepFouls()
	}
}

// Busy sahada bir eşya ya da davetsiz misafir olduğunu söyler.
func (m *Match) Busy() bool {
	return m.Items != [maxItems]Item{} || m.Runners != [MaxRunners]Runner{}
}

// stepEvents saha boşken bekler, süre dolunca tek bir olay başlatır.
func (m *Match) stepEvents() {
	if m.Busy() {
		return
	}
	if m.nextEvent -= DT; m.nextEvent > 0 {
		return
	}
	if kind := m.pickEvent(); kind != NoItem {
		m.unleash(kind)
	}
	if m.Busy() { // atılamadıysa (hedef sahada değil) hemen yeniden dener
		m.nextEvent = float64(m.Rules.Wait)
	}
}

// pickEvent sıradaki olayı seçer. Olayların yarısından çoğu eşyadır ve gol
// sevincinde yalnızca eşya atılır.
func (m *Match) pickEvent() ItemKind {
	const guest, thrown = 3, 10 // seçilme payları
	var bag []ItemKind
	if m.Phase == Playing {
		for _, k := range []ItemKind{DogComes, CatComes, FansInvade} {
			for range guest {
				if m.Rules.Allows(k) {
					bag = append(bag, k)
				}
			}
		}
	}
	if item := m.pickItem(); item != NoItem {
		for range thrown {
			bag = append(bag, item)
		}
	}
	if len(bag) == 0 {
		return NoItem
	}
	return bag[m.rng.IntN(len(bag))]
}

// unleash seçilen olayı başlatır.
func (m *Match) unleash(kind ItemKind) {
	switch kind {
	case DogComes:
		m.Runners[DogSlot] = m.guest(StrayDog, 14)
		m.emit(EvBark, 1)
	case CatComes:
		m.Runners[CatSlot] = m.guest(StrayCat, 13)
		m.emit(EvMeow, 0.6)
	case FansInvade:
		m.Runners[FanSlot] = m.guest(Invader, 8+3*m.rng.Float64())
		// Görevli biraz geç uyanır.
		m.Runners[guardSlot] = Runner{Kind: Guard, Pos: Vec{FieldW / 2, standY - 260}}
		m.emit(EvInvade, 1)
	default:
		m.throw(kind)
	}
}

// guest kendi tribününün önünde beliren bir davetsiz misafirdir. İki takımdan
// eşit sayıda çıkar; eşitlikte kura çekilir.
func (m *Match) guest(kind RunnerKind, life float64) Runner {
	t := Team(m.rng.IntN(2))
	if m.turn[t] > m.turn[t.Other()] {
		t = t.Other()
	}
	m.turn[t]++
	x := FieldW * (0.1 + 0.35*m.rng.Float64()) // ev sahibi solda oturur
	if t == Away {
		x = FieldW - x
	}
	return Runner{Kind: kind, Team: t, Pos: Vec{x, standY}, life: life}
}

// quarry taraftarla kedinin peşine düştüğü yerdir: top; top kendi takımındaysa
// ya da kalecinin elindeyse topa en yakın rakip.
func (m *Match) quarry(t Team) Vec {
	if m.Owner >= 0 && (m.Players[m.Owner].Team == t || m.Players[m.Owner].Keeper()) {
		return m.Players[m.nearest(t.Other(), m.Ball.Pos, -1)].Pos
	}
	return m.Ball.Pos
}

// punt topu başıboş bırakıp t'nin hücum ettiği kaleye doğru, kabaca yollar.
func (m *Match) punt(t Team, speed float64) {
	a := (m.rng.Float64()*2 - 1) * 0.6
	to := t.TargetGoal().Sub(m.Ball.Pos).Norm()
	sin, cos := math.Sincos(a)
	m.Owner, m.passTo, m.holdTime, m.sinceKick = -1, -1, 0, 0
	m.resetCharge()
	m.Ball.Vel = Vec{to.X*cos - to.Y*sin, to.X*sin + to.Y*cos}.Mul(speed)
}

func (m *Match) cheer(t Team, by float64) {
	m.Mood[t] = clamp(m.Mood[t]+by, -1, 1)
	m.Mood[t.Other()] = clamp(m.Mood[t.Other()]-by, -1, 1)
}

// knock oyuncuyu sec saniye yere serer; bazen sakatlar.
func (m *Match) knock(i int, sec float64) bool { return m.knockHard(i, sec, hurtChance) }

// knockHard oyuncuyu hurt olasılıkla sakatlayarak yere serer; top ondaysa kaçar.
func (m *Match) knockHard(i int, sec, hurt float64) bool {
	p := &m.Players[i]
	if p.safe > 0 || p.dodge > 0 || p.Out != OnPitch {
		return false
	}
	p.Down, p.Stun, p.safe = sec, max(p.Stun, sec), sec+safeTime
	p.Lunge, p.foul, p.Vel = 0, false, Vec{}
	if m.Owner == i {
		m.Owner, m.holdTime = -1, 0
		m.resetCharge()
	}
	if m.passTo == i {
		m.passTo = -1
	}
	if m.rng.Float64() < hurt {
		p.Hurt = hurtTime
	}
	m.cheer(p.Team, -0.12)
	return true
}

func (m *Match) stepItems() {
	for k := range m.Items {
		it := &m.Items[k]
		if it.Kind == NoItem {
			continue
		}
		flying := !it.Landed()
		it.Age += DT
		if !it.Landed() {
			continue
		}
		stat := ItemStats[it.Kind]
		if stat.Slick {
			m.slip(it)
		} else if flying {
			for i := range m.Players {
				if m.Players[i].Pos.Dist(it.To) < itemHit*stat.Reach && m.knockHard(i, stat.Down, stat.Hurt) {
					m.emit(EvBonk, 1)
				}
			}
			if m.Ref.Pos.Dist(it.To) < itemHit*stat.Reach && m.Ref.Down <= 0 { // hakem bayılınca kimseyi göremez
				m.Ref.Down = stat.Down + 1.5
				m.emit(EvBonk, 1)
			}
			if stat.Splat {
				m.emit(EvSplat, 1)
			}
		}
		if rest := it.Age - it.Flight; rest > litter && (!stat.Slick || rest > peelTime) {
			*it = Item{}
		}
	}
}

// slip kaygan eşyaya basanı kaydırır; eşya ezilir.
func (m *Match) slip(it *Item) {
	stat := ItemStats[it.Kind]
	for i := range m.Players {
		if m.Players[i].Pos.Dist(it.To) < (PlayerR+4)*stat.Reach && m.knockHard(i, stat.Down, stat.Hurt) {
			m.emit(EvSlip, 1)
			*it = Item{}
			return
		}
	}
}

// throw keyfi daha kötü olan tribünden rakip bir oyuncuya eşya atar.
func (m *Match) throw(kind ItemKind) {
	anger := func(t Team) float64 { return 1 + 3*max(0, -m.Mood[t]) }
	by := Home
	if m.rng.Float64()*(anger(Home)+anger(Away)) > anger(Home) {
		by = Away
	}
	if m.Phase == GoalScored {
		by = m.LastScorer.Other()
	}
	p := &m.Players[m.index(by.Other(), m.rng.IntN(m.Rules.Players))]
	if p.Out != OnPitch {
		return
	}
	from := Vec{FieldW * (0.04 + 0.42*m.rng.Float64()), standY} // ev sahibi solda oturur
	if by == Away {
		from.X = FieldW - from.X
	}
	it := Item{Kind: kind, From: from}
	it.Flight = 0.8 + from.Dist(p.Pos)/750
	// Koşana önünden atılır; isabet kesin değildir, gören kaçabilir.
	miss := Vec{m.rng.Float64()*2 - 1, m.rng.Float64()*2 - 1}.Mul(42)
	aim := p.Pos.Add(p.Vel.Mul(it.Flight * 0.6)).Add(miss)
	it.To = Vec{clamp(aim.X, PlayerR, FieldW-PlayerR), clamp(aim.Y, PlayerR, FieldH-PlayerR)}
	m.Items[0] = it
}

func (m *Match) stepRunners() {
	guard := &m.Runners[guardSlot]
	prey := -1
	for k := range guardSlot {
		r := &m.Runners[k]
		if r.Kind == NoRunner {
			continue
		}
		r.life, r.kickCD = r.life-DT, max(0, r.kickCD-DT)
		switch {
		case r.Caught:
			r.run(Vec{r.Pos.X, 2 * standY}, guardRun*0.55)
		case r.life <= 0: // yorulan kendi çıkar
			r.run(Vec{r.Pos.X, 2 * standY}, invaderRun)
		default:
			m.troll(r, guard)
			if prey < 0 || guard.Pos.Dist(r.Pos) < guard.Pos.Dist(m.Runners[prey].Pos) {
				prey = k
			}
		}
		if (r.Caught || r.life <= 0) && r.Pos.Y < standY {
			*r = Runner{}
		}
	}
	if guard.Kind == NoRunner {
		return
	}
	if prey >= 0 {
		r := &m.Runners[prey]
		guard.run(r.Pos.Add(r.Vel.Mul(0.15)), guardRun)
		if guard.Pos.Dist(r.Pos) < runnerReach {
			r.Caught = true
		}
		return
	}
	guard.run(Vec{guard.Pos.X, 2 * standY}, guardRun*0.55)
	if guard.Pos.Y < standY {
		*guard = Runner{}
	}
}

// run kişiyi hedefe koşturur.
func (r *Runner) run(to Vec, speed float64) {
	want := to.Sub(r.Pos).Norm().Mul(speed)
	r.Vel = r.Vel.Add(want.Sub(r.Vel).Limit(1100 * DT))
	r.Pos = r.Pos.Add(r.Vel.Mul(DT))
}

// troll sahadaki taraftarın işidir: topu kendi takımının hücum ettiği kaleye
// vurur, rakiplere çarpar, görevliden kaçar.
func (m *Match) troll(r *Runner, guard *Runner) {
	if r.kickCD <= 0 {
		r.target = m.quarry(r.Team)
	} else if r.Pos.Dist(r.target) < 30 {
		r.target = Vec{60 + (FieldW-120)*m.rng.Float64(), 60 + (FieldH-120)*m.rng.Float64()}
	}
	to := r.target.Sub(r.Pos).Norm()
	if away := r.Pos.Sub(guard.Pos); away.Len() < 120 {
		to = to.Add(away.Norm().Mul(1.1))
	}
	r.run(r.Pos.Add(to.Mul(100)), invaderRun)
	if m.Phase != Playing {
		return
	}
	held := m.Owner >= 0 && (m.Players[m.Owner].Keeper() || m.Players[m.Owner].Team == r.Team)
	if r.kickCD <= 0 && !held && r.Pos.Dist(m.Ball.Pos) < runnerReach+BallR {
		m.punt(r.Team, 420+280*m.rng.Float64())
		m.emit(EvKick, 0.6)
		r.kickCD, r.target = 2.5, r.Pos
	}
	for i := range m.Players {
		if p := &m.Players[i]; p.Team != r.Team && p.Pos.Dist(r.Pos) < runnerReach && m.knock(i, 0.9) {
			m.emit(EvBonk, 0.7)
		}
	}
}

// trick oyuncunun hilesidir: top ayağındaysa çalım, değilse tekme.
func (m *Match) trick(i int) bool {
	p := &m.Players[i]
	if !m.Rules.Crazy || !m.Rules.Allows(Tricks) || p.trickCD > 0 || p.Stun > 0 || p.Lunge > 0 || p.Out != OnPitch {
		return false
	}
	if m.Owner == i {
		m.dribble(i)
		return true
	}
	best, bestD := -1, foulRange
	for s := range m.Rules.Players {
		j := m.index(p.Team.Other(), s)
		if d := m.Players[j].Pos.Dist(p.Pos); d < bestD && m.Players[j].Down <= 0 && m.Players[j].Out == OnPitch {
			best, bestD = j, d
		}
	}
	dir := p.Facing
	if best >= 0 {
		dir = m.Players[best].Pos.Sub(p.Pos)
	}
	p.tackleCD = 0
	m.lunge(p, dir)
	p.foul, p.trickCD = true, trickWait
	return true
}

// dribble yakındaki rakiplerin başını döndürüp aralarından sıyrılır. Dört
// seferden birinde çalım atan kendi ayağına takılır.
func (m *Match) dribble(i int) {
	p := &m.Players[i]
	p.trickCD = trickWait
	m.emit(EvTrick, 1)
	if m.rng.Float64() < 0.25 {
		m.knock(i, 0.8)
		return
	}
	p.dodge, p.Vel = dodgeTime, p.Facing.Mul(trickDash)
	for s := 1; s < m.Rules.Players; s++ {
		if o := &m.Players[m.index(p.Team.Other(), s)]; o.Pos.Dist(p.Pos) < trickRange {
			o.Stun, o.Lunge = max(o.Stun, dizzyTime), 0
			m.cheer(p.Team, 0.08)
		}
	}
	if m.Ref.Sees(p.Pos) {
		m.book(i, YellowCard)
	}
}

// stepFouls tekme atanın değdiği rakibi yere serer.
func (m *Match) stepFouls() {
	for i := range m.Players {
		p := &m.Players[i]
		if !p.foul {
			continue
		}
		for s := range m.Rules.Players {
			j := m.index(p.Team.Other(), s)
			if m.Players[j].Pos.Dist(p.Pos) < foulReach && m.knock(j, foulDown) {
				p.foul = false
				m.emit(EvBonk, 1)
				if m.Ref.Sees(p.Pos) {
					card := YellowCard
					if hurt := m.Players[j].Hurt; hurt == hurtTime { // sakatladı: doğrudan kırmızı
						card = RedCard
					}
					m.book(i, card)
					return
				}
				break
			}
		}
	}
}

// aiTricks yapay zekânın yönettiği oyunculara ara sıra hile yaptırır.
func (m *Match) aiTricks() {
	for i := range m.Players {
		p := &m.Players[i]
		if p.Keeper() || i == m.Controlled[p.Team] || m.Frozen[p.Team] || p.Out != OnPitch {
			continue
		}
		o := m.nearest(p.Team.Other(), p.Pos, -1)
		near := m.Players[o].Pos.Dist(p.Pos)
		chance := 0.0
		switch {
		case m.Owner == i && near < 60:
			chance = 0.9
		case m.Owner != i && near < 50 && m.Players[o].Down <= 0:
			chance = 0.16
		}
		if m.Ref.Sees(p.Pos) { // çoğu hakemin gözü önünde uslu durur
			chance *= 0.12
		}
		if chance > 0 && m.rng.Float64() < chance*DT {
			m.trick(i)
		}
	}
}
