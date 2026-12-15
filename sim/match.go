package sim

import (
	"math"
	"math/rand/v2"
)

const (
	DT         = 1.0 / 60
	HalfLength = 90 // varsayılan devre süresi (sn)

	kickoffWait  = 1.0
	kickoffGrace = 1.2 // santradan sonra rakip bu süre top kapamaz
	goalWait     = 2.6
	halfTimeWait = 3.0

	touchDist   = PlayerR + BallR + 5
	keeperReach = PlayerR + BallR + 7
	stealDist   = PlayerR + BallR + 12
	loseDist    = 48.0
	controlMax  = 640.0 // bundan hızlı top ayakta durmaz, seker

	shotMin    = 500.0
	shotMax    = 1000.0
	chargeTime = 0.8
	passArrive = 190.0 // pasın alıcıya ulaştığı hız
	passMax    = 820.0
)

type Phase int

const (
	Kickoff Phase = iota
	Playing
	GoalScored
	HalfTime
	FullTime
	Entrance // takımlar sahaya çıkıyor; yalnızca Enter ile başlayan maçta
	phaseCount
)

// Input insan oyuncunun bir karedeki girdisidir. Shoot basılı tutulma
// durumudur; Pass yalnızca basıldığı karede true olur.
type Input struct {
	Move   Vec
	Sprint bool
	Shoot  bool
	Pass   bool
	Sub    bool // oyuncu değiştir; basıldığı karede true
	Trick  bool // trol modunda tekme ya da çalım; Pass gibi basıldığı karede true
}

// Match tek bir maçın bütün durumudur.
type Match struct {
	Rules      Rules    // SetRules ile değişir
	Players    []Player // önce Home, sonra Away; her takımda ilk sıra kalecinin
	Ball       Ball
	Owner      int    // topu süren oyuncu, yoksa -1
	Controlled [2]int // takım başına insanın yönettiği oyuncu, insan yoksa -1
	Score      [2]int
	Phase      Phase
	Half       int        // 1'den başlar
	Clock      float64    // bu devrede geçen süre
	Charge     [2]float64 // takım başına şut gücü 0..1
	LastScorer Team
	Events     []Event // yalnızca son Step çağrısında olanlar

	HalfLength   float64 // devre süresi (sn); başlamadan değiştirilebilir
	ManualSwitch bool    // true ise oyuncu değişimi yalnızca tuşla olur

	// Test modu: takımı yerinde dondurur, saati durdurur.
	Frozen       [2]bool
	ClockStopped bool

	Ref   Referee
	Bench [2][BenchSize]Reserve

	Craze // trol modunun durumu

	entry      entrance
	humans     int // 0: gösteri, 1: Home insan, 2: iki takım da insan
	charging   [2]bool
	prevShoot  [2]bool
	timer      float64 // evre sayacı
	switchLock [2]float64
	passTo     int // pasın hedefi, yoksa -1
	holdTime   float64
	sinceKick  float64 // son vuruştan beri geçen süre
	skills     [2]skill
	shapes     [2]Shape
	sheets     [2][SquadSize]Sheet
	rng        *rand.Rand
}

// NewMatch yeni bir maç kurar. humans insan sayısıdır (0-2): ilki Home'u,
// ikincisi Away'i yönetir. d, Away takımının becerisidir; iki kişilik maçta
// eşitlik için Normal verilmelidir.
func NewMatch(d Difficulty, humans int, seed uint64) *Match {
	m := &Match{Half: 1, humans: humans, rng: rand.New(rand.NewPCG(seed, 7))}
	m.skills = [2]skill{skills[Normal], skills[d]}
	m.SetRules(DefaultRules)
	return m
}

func (m *Match) setupKickoff(t Team) {
	m.returnAll()
	m.placeRef()
	for i := range m.Players {
		p := &m.Players[i]
		if p.Out != OnPitch {
			continue
		}
		pos := m.spot(p.Team, p.Slot)
		pos.X = min(pos.X, 0.40) // herkes kendi yarısında
		p.Pos = toField(p.Team, pos)
		p.Vel, p.want, p.Facing = Vec{}, Vec{}, Vec{p.Team.Dir(), 0}
		p.Stun, p.Lunge, p.kickCD, p.tackleCD, p.think = 0, 0, 0, 0, 0.3
		if p.Team != t {
			p.tackleCD = kickoffGrace
		}
	}
	m.clearCraze()
	k := m.front(t)
	m.Players[k].Pos = Vec{FieldW/2 - t.Dir()*(PlayerR+BallR+3), FieldH / 2}
	m.Ball = Ball{Pos: Vec{FieldW / 2, FieldH / 2}}
	m.Owner, m.passTo, m.holdTime = k, -1, 0
	m.resetCharge()
	m.switchLock = [2]float64{}
	m.Controlled = [2]int{-1, -1}
	for h := range m.humans {
		m.Controlled[h] = m.front(Team(h))
	}
	m.Phase, m.timer = Kickoff, kickoffWait
}

func (m *Match) resetCharge() { m.charging, m.Charge = [2]bool{}, [2]float64{} }

// Step maçı bir kare (DT) ilerletir. in takım sırasıyladır; insanın
// yönetmediği takımın girdisi yok sayılır.
func (m *Match) Step(in [2]Input) {
	var pressed [2]bool
	for t := range in {
		pressed[t] = in[t].Shoot && !m.prevShoot[t]
		m.prevShoot[t] = in[t].Shoot
	}
	m.Events = m.Events[:0]

	switch m.Phase {
	case FullTime:
		return
	case Entrance:
		m.stepEntrance(in, pressed)
		return
	case Kickoff:
		if m.timer -= DT; m.timer <= 0 {
			m.Phase = Playing
			m.emit(EvWhistle, 1)
		}
		return
	case HalfTime:
		if m.timer -= DT; m.timer <= 0 {
			m.Half, m.Clock = m.Half+1, 0
			for i := range m.Players {
				m.Players[i].Stamina = 1
			}
			m.setupKickoff(Team((m.Half - 1) % 2)) // devreleri sırayla başlatırlar
		}
		return
	case GoalScored:
		m.Ball.settleInNet(DT)
		if m.Rules.Crazy {
			m.crazyStep()
		}
		m.stepRef()
		m.celebrate()
		if m.timer -= DT; m.timer > 0 {
			return
		}
		if m.decided() {
			m.Phase = FullTime
			m.emit(EvFullWhistle, 1)
			return
		}
		m.setupKickoff(m.LastScorer.Other())
		return
	}

	if m.Ref.Show > 0 { // kart gösteriliyor: oyun durur
		if m.Ref.Show -= DT; m.Ref.Show <= 0 {
			m.Ref.Show = 0
			m.freeKick()
		}
		return
	}
	if !m.ClockStopped {
		m.Clock += DT
	}
	if m.Clock >= m.HalfLength {
		m.Clock = m.HalfLength
		m.resetCharge()
		if m.Half < m.Rules.Halves {
			m.Phase, m.timer = HalfTime, halfTimeWait
			m.emit(EvHalfWhistle, 1)
		} else {
			m.Phase = FullTime
			m.emit(EvFullWhistle, 1)
		}
		return
	}

	m.sinceKick += DT
	for i := range m.Players {
		p := &m.Players[i]
		p.tickTimers(DT)
		p.want, p.sprint = Vec{}, false
	}
	if m.Rules.Crazy {
		m.crazyStep()
	}
	m.stepRef()
	m.stepBench()
	m.freeze()
	for h := range m.humans {
		m.updateControl(Team(h))
	}
	m.runAI()
	if m.Rules.Crazy {
		m.aiTricks()
	}
	for h := range m.humans {
		m.applyInput(Team(h), in[h], pressed[h])
	}
	for i := range m.Players {
		if m.Players[i].Out == OnPitch {
			m.Players[i].move(DT, i == m.Owner)
		}
	}
	m.separatePlayers()
	m.updateBall()
}

// updateControl t takımındaki insanın hangi oyuncuyu yöneteceğini seçer.
func (m *Match) updateControl(t Team) {
	m.switchLock[t] = max(0, m.switchLock[t]-DT)
	if m.Owner >= 0 && m.Players[m.Owner].Team == t {
		if !m.Players[m.Owner].Keeper() {
			m.Controlled[t] = m.Owner
		}
		return
	}
	if m.passTo >= 0 && m.Players[m.passTo].Team == t {
		m.Controlled[t] = m.passTo
		return
	}
	if gone := m.Players[m.Controlled[t]].Out != OnPitch; !gone && (m.switchLock[t] > 0 || m.ManualSwitch) {
		return
	}
	// Seçimin iki oyuncu arasında titrememesi için belirgin fark aranır.
	n := m.nearest(t, m.Ball.Pos, -1)
	if m.Players[n].away(m.Ball.Pos)+40 < m.Players[m.Controlled[t]].away(m.Ball.Pos) {
		m.Controlled[t] = n
	}
}

// nearest takımın pos'a en yakın saha oyuncusudur (kaleci hariç). except
// takımın tek saha oyuncusuysa -1 döner.
func (m *Match) nearest(t Team, pos Vec, except int) int {
	best, bestD := -1, math.Inf(1)
	for s := 1; s < m.Rules.Players; s++ {
		i := m.index(t, s)
		if d := m.Players[i].away(pos); i != except && d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

func (m *Match) applyInput(t Team, in Input, pressed bool) {
	p := &m.Players[m.Controlled[t]]
	if in.Sub && m.substitute(t) || p.Out != OnPitch {
		return
	}
	move := in.Move.Limit(1)
	receiving := m.passTo == m.Controlled[t] && m.Owner < 0
	if move == (Vec{}) && receiving {
		// Tuşa basılmıyorsa alıcı kendiliğinden topa yürür.
		m.seek(m.Controlled[t], m.intercept(p), false)
	} else {
		p.want, p.sprint = move, in.Sprint
	}

	if in.Trick && m.trick(m.Controlled[t]) {
		return
	}
	if m.Owner != m.Controlled[t] {
		m.charging[t], m.Charge[t] = false, 0
		if pressed {
			dir := p.Facing
			if to := m.Ball.Pos.Sub(p.Pos); to.Len() < 90 {
				dir = to // yakındaki topa doğru hamle yap
			}
			m.lunge(p, dir)
		}
		if in.Pass {
			if m.Owner == m.index(t, 0) {
				m.holdTime = keeperHold // kaleci beklemeden oyunu kursun
			} else if m.Owner < 0 || m.Players[m.Owner].Team != t {
				if n := m.nearest(t, m.Ball.Pos, m.Controlled[t]); n >= 0 {
					m.Controlled[t] = n
					m.passTo, m.switchLock[t] = -1, 1
				}
			}
		}
		return
	}

	if in.Pass {
		m.humanPass(t, move)
		return
	}
	if pressed {
		m.charging[t] = true
	}
	if !m.charging[t] {
		return
	}
	if in.Shoot {
		m.Charge[t] = min(1, m.Charge[t]+DT/chargeTime*p.charge)
		return
	}
	m.kick(m.Controlled[t], m.stray(m.aimShot(p), p.shotErr), (shotMin+(shotMax-shotMin)*m.Charge[t])*p.shot)
}

// aimShot bakış yönünü kullanır; yön kaleye yakınsa şutu direklerin içine çeker.
func (m *Match) aimShot(p *Player) Vec {
	goal := p.Team.TargetGoal()
	dx := goal.X - m.Ball.Pos.X
	if p.Facing.X*p.Team.Dir() < 0.3 {
		return p.Facing
	}
	y := m.Ball.Pos.Y + p.Facing.Y/p.Facing.X*dx
	if math.Abs(y-goal.Y) > GoalHalf+170 {
		return p.Facing
	}
	margin := GoalHalf - BallR - PostR - 4
	return Vec{goal.X, clamp(y, goal.Y-margin, goal.Y+margin)}.Sub(m.Ball.Pos)
}

func (m *Match) humanPass(t Team, move Vec) {
	p := &m.Players[m.Controlled[t]]
	dir := p.Facing
	if move != (Vec{}) {
		dir = move.Norm()
	}
	best, bestScore := -1, math.Inf(-1)
	for s := 1; s < m.Rules.Players; s++ {
		i := m.index(t, s)
		to := m.Players[i].Pos.Sub(p.Pos)
		cos := to.Norm().Dot(dir)
		if i == m.Controlled[t] || cos < 0.35 || m.Players[i].Out != OnPitch {
			continue
		}
		if score := 2*cos - to.Len()/600 + 0.3*m.openness(t, p.Pos, m.Players[i].Pos); score > bestScore {
			best, bestScore = i, score
		}
	}
	if best < 0 {
		m.kick(m.Controlled[t], dir, 420)
		return
	}
	m.passBall(m.Controlled[t], best)
}

// openness 0..1: rakipler from-to pas hattından ne kadar uzak.
func (m *Match) openness(t Team, from, to Vec) float64 {
	d := math.Inf(1)
	for s := range m.Rules.Players {
		d = min(d, SegDist(m.Players[m.index(t.Other(), s)].Pos, from, to))
	}
	return clamp(d/70, 0, 1)
}

func (m *Match) passBall(from, to int) {
	r := &m.Players[to]
	d := r.Pos.Dist(m.Ball.Pos)
	lead := r.Pos.Add(r.Vel.Mul(0.5 * d / 400)) // koşu yoluna
	lead.X = clamp(lead.X, 30, FieldW-30)
	lead.Y = clamp(lead.Y, 30, FieldH-30)
	dir := lead.Sub(m.Ball.Pos)
	// Üstel sürtünmede hız yolla doğrusal azalır: v(d) = v0 - friction*d.
	p := &m.Players[from]
	m.kick(from, m.stray(dir, p.passErr), min(passMax, passArrive+friction*dir.Len())*p.pass)
	m.passTo = to
}

// stray yönü en fazla limit radyan rastgele saptırır.
func (m *Match) stray(dir Vec, limit float64) Vec {
	if limit == 0 {
		return dir
	}
	s, c := math.Sincos((m.rng.Float64()*2 - 1) * limit)
	return Vec{dir.X*c - dir.Y*s, dir.X*s + dir.Y*c}
}

func (m *Match) kick(i int, dir Vec, speed float64) {
	p := &m.Players[i]
	d := dir.Norm()
	if d == (Vec{}) {
		d = p.Facing
	}
	p.Facing, p.kickCD = d, 0.35
	m.Ball.Vel = d.Mul(speed)
	m.emit(EvKick, speed/shotMax)
	m.Owner, m.passTo, m.holdTime = -1, -1, 0
	m.resetCharge()
	m.sinceKick = 0
}

func (m *Match) lunge(p *Player, dir Vec) {
	if p.startLunge(dir) {
		m.emit(EvLunge, 1)
	}
}

func (m *Match) separatePlayers() {
	for i := range m.Players {
		for j := i + 1; j < len(m.Players); j++ {
			a, b := &m.Players[i], &m.Players[j]
			if a.Out != OnPitch || b.Out != OnPitch {
				continue
			}
			d := b.Pos.Sub(a.Pos)
			over := 2*PlayerR - d.Len()
			if over <= 0 {
				continue
			}
			n := d.Norm()
			if n == (Vec{}) {
				n = Vec{0, 1}
			}
			a.Pos = a.Pos.Sub(n.Mul(over / 2))
			b.Pos = b.Pos.Add(n.Mul(over / 2))
			a.clampToField()
			b.clampToField()
		}
	}
}

func (m *Match) take(i int) {
	m.Owner, m.passTo, m.holdTime = i, -1, 0
	m.resetCharge()
	p := &m.Players[i]
	p.Lunge = 0
	p.think = m.skills[p.Team].think
}

func (m *Match) updateBall() {
	m.trySteal()
	if m.DogHasBall() {
		m.dogBall()
	}
	if m.Owner >= 0 {
		p := &m.Players[m.Owner]
		spot := p.Pos.Add(p.Facing.Mul(PlayerR + BallR + 3))
		if p.Keeper() {
			// Kaleci topu elinde tutar; kendi kalesine taşıyamaz.
			m.Ball.Pos = Vec{clamp(spot.X, BallR, FieldW-BallR), clamp(spot.Y, BallR, FieldH-BallR)}
			m.Ball.Vel = Vec{}
			return
		}
		// Top ayağa yapışmaz: öndeki noktaya yay gibi çekilir.
		m.Ball.Vel = p.Vel.Add(spot.Sub(m.Ball.Pos).Mul(14))
		if p.Pos.Dist(m.Ball.Pos) > loseDist {
			m.Owner = -1
		}
	}
	scorer, goal := m.Ball.step(DT)
	m.emitImpact(EvPost, m.Ball.postHit)
	if m.Owner < 0 { // sürülen top çizgiye sürtünürken ses çıkmasın
		m.emitImpact(EvWall, m.Ball.wallHit)
	}
	if goal {
		m.emit(EvGoal, 1)
		m.Score[scorer]++
		m.LastScorer = scorer
		if m.Rules.Crazy {
			m.cheer(scorer, 1)
		}
		m.Phase, m.timer = GoalScored, goalWait
		m.Owner, m.passTo = -1, -1
		m.resetCharge()
		return
	}
	if m.Owner < 0 && !m.DogHasBall() {
		m.tryTouch()
	}
}

func (m *Match) trySteal() {
	if m.Owner < 0 || m.Players[m.Owner].Keeper() || m.Players[m.Owner].dodge > 0 {
		return
	}
	victim := &m.Players[m.Owner]
	for i := range m.Players {
		p := &m.Players[i]
		if p.Team != victim.Team && p.Lunge > 0 && p.Pos.Dist(m.Ball.Pos) < stealDist+p.reach {
			victim.Stun = stolenStun
			m.emit(EvSteal, 1)
			m.take(i)
			return
		}
	}
}

// tryTouch sahipsiz topa en yakın uygun oyuncunun dokunmasını sağlar.
func (m *Match) tryTouch() {
	best, bestD := -1, math.Inf(1)
	for i := range m.Players {
		p := &m.Players[i]
		reach := touchDist
		if p.Keeper() {
			reach = keeperReach + max(0, p.reach)
		}
		if d := p.Pos.Dist(m.Ball.Pos); p.canPlay() && d < reach && d < bestD {
			best, bestD = i, d
		}
	}
	if best < 0 {
		return
	}
	p := &m.Players[best]
	limit := controlMax
	if p.Keeper() {
		limit = m.skills[p.Team].save * p.save
	}
	speed := m.Ball.Vel.Sub(p.Vel).Len()
	if speed <= limit {
		if p.Keeper() {
			m.emitImpact(EvSave, speed)
		}
		m.take(best)
		return
	}
	// Çok sert top: oyuncudan seker.
	n := m.Ball.Pos.Sub(p.Pos).Norm()
	if vn := m.Ball.Vel.Dot(n); vn < 0 {
		m.Ball.Vel = m.Ball.Vel.Sub(n.Mul(2 * vn)).Mul(0.45)
		p.kickCD = 0.15
		if p.Keeper() {
			m.emitImpact(EvSave, speed)
		} else {
			m.emitImpact(EvBlock, speed)
		}
		m.passTo = -1
	}
}

// celebrate golden sonra atan takımı köşeye koşturur.
func (m *Match) celebrate() {
	corner := Vec{m.LastScorer.TargetGoal().X - m.LastScorer.Dir()*90, 70}
	for i := range m.Players {
		p := &m.Players[i]
		if p.Out != OnPitch {
			continue
		}
		p.Stun, p.Lunge, p.want, p.sprint = p.Down, 0, Vec{}, false
		if p.Team == m.LastScorer && !p.Keeper() {
			p.want = corner.Sub(p.Pos).Mul(1.0 / 60)
		}
		p.move(DT, false)
	}
	m.separatePlayers()
}
