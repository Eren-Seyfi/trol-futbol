package sim

import "math"

// Card hakemin gösterdiği karttır.
type Card int

const (
	NoCard Card = iota
	YellowCard
	RedCard
	cardCount
)

const (
	refRun   = 215.0
	refTurn  = 3.2   // radyan/sn: başı topun gerisinde kalır
	refStand = 125.0 // topa bu kadar uzak durur
	showTime = 1.7   // kart gösterilirken oyun durur

	exitRun   = 150.0
	exile     = 5.0  // kırmızı karttan sonra yedek bu kadar sonra girer
	longExile = 12.0 // yedek yoksa ve sahada kimse kalmadıysa dönüş süresi
)

// Hakemin gördüğü alan: açısının yarısı (radyan) ve uzaklığı. Ekranda da aynen
// çizilir ki oyuncu nerede hile yapabileceğini bilsin.
const (
	SightHalf = 1.0
	SightFar  = 300.0
)

// Referee maçın hakemidir. Yalnızca baktığı yöndeki hileleri görür.
type Referee struct {
	Pos, Vel Vec
	Look     Vec     // baktığı yön
	Busy     float64 // >0 iken telefonuna bakıyor
	Down     float64 // >0 iken yerde; kafasına bir şey geldi
	Show     float64 // >0 iken kart gösteriyor ve oyun duruyor
	Card     Card    // son gösterdiği kart
	On       int     // kartı gören oyuncu

	nextBusy float64
}

// Sees hakemin sahanın o noktasını gördüğünü söyler.
func (r *Referee) Sees(pos Vec) bool {
	to := pos.Sub(r.Pos)
	return r.Busy <= 0 && r.Down <= 0 && to.Len() < SightFar && to.Norm().Dot(r.Look) > math.Cos(SightHalf)
}

// placeRef hakemi santraya koyar.
func (m *Match) placeRef() {
	m.Ref = Referee{Pos: Vec{FieldW / 2, FieldH/2 - 95}, Look: Vec{0, 1}, nextBusy: m.Ref.nextBusy}
}

// stepRef hakemi topun yakınında tutar. Trol modunda arada telefonuna dalar.
func (m *Match) stepRef() {
	r := &m.Ref
	r.Down, r.Busy = max(0, r.Down-DT), max(0, r.Busy-DT)
	if r.Down > 0 {
		r.Vel = Vec{}
		return
	}
	if m.Rules.Crazy && r.Busy <= 0 {
		if r.nextBusy -= DT; r.nextBusy <= 0 {
			r.Busy, r.nextBusy = 2+2*m.rng.Float64(), 4+5*m.rng.Float64()
		}
	}
	ball := m.Ball.Pos
	// Topla sahanın ortası arasında, biraz yanda durur: pas yolunu kesmez.
	in := Vec{FieldW / 2, FieldH / 2}.Sub(ball).Norm()
	if in == (Vec{}) {
		in = Vec{0, -1}
	}
	side := Vec{-in.Y, in.X}
	spot := ball.Add(in.Add(side.Mul(0.6)).Norm().Mul(refStand))
	want := spot.Sub(r.Pos).Mul(1.0 / 40).Limit(1).Mul(refRun)
	if r.Busy > 0 {
		want = Vec{}
	}
	r.Vel = r.Vel.Add(want.Sub(r.Vel).Limit(700 * DT))
	r.Pos = r.Pos.Add(r.Vel.Mul(DT))
	r.Pos = Vec{clamp(r.Pos.X, PlayerR, FieldW-PlayerR), clamp(r.Pos.Y, PlayerR, FieldH-PlayerR)}
	if to := ball.Sub(r.Pos).Norm(); r.Busy <= 0 && to != (Vec{}) {
		r.Look = turn(r.Look, to, refTurn*DT)
	}
}

// book hilesi görülen oyuncuya kart gösterir. İkinci sarı kırmızıdır.
func (m *Match) book(i int, card Card) {
	p := &m.Players[i]
	if m.Phase != Playing || m.Ref.Show > 0 || p.Out != OnPitch {
		return
	}
	if card == YellowCard {
		if p.Yellow++; p.Yellow > 1 {
			card = RedCard
		}
	}
	m.Ref.Show, m.Ref.Card, m.Ref.On = showTime, card, i
	m.Ref.Look = p.Pos.Sub(m.Ref.Pos).Norm()
	if m.Ref.Look == (Vec{}) {
		m.Ref.Look = Vec{0, 1}
	}
	m.resetCharge()
	m.emit(EvCard, float64(card)/2)
	m.cheer(p.Team, -0.3)
}

// freeKick kart gösterildikten sonra topu öbür takıma verir.
func (m *Match) freeKick() {
	p := &m.Players[m.Ref.On]
	if m.Ref.Card == RedCard {
		m.sendOff(m.Ref.On)
	}
	for i := range m.Players {
		if o := &m.Players[i]; o.Team == p.Team { // hemen üstüne çullanmasınlar
			o.Lunge, o.foul, o.tackleCD = 0, false, max(o.tackleCD, kickoffGrace)
		}
	}
	p.trickCD = 2 * trickWait
	taker := m.nearest(p.Team.Other(), p.Pos, -1)
	if m.Players[taker].Out != OnPitch {
		taker = m.index(p.Team.Other(), 0)
	}
	t := &m.Players[taker]
	t.Down, t.Stun, t.kickCD = 0, 0, 0
	t.safe = safeTime
	if dir := t.Team.TargetGoal().Sub(t.Pos).Norm(); dir != (Vec{}) {
		t.Facing = dir
	}
	if m.DogHasBall() {
		m.Runners[DogSlot].Caught, m.Runners[DogSlot].life = false, 0
	}
	m.take(taker)
	spot := t.Pos.Add(t.Facing.Mul(PlayerR + BallR + 3))
	m.Ball = Ball{Pos: Vec{clamp(spot.X, BallR, FieldW-BallR), clamp(spot.Y, BallR, FieldH-BallR)}}
	m.emit(EvWhistle, 0.6)
}
