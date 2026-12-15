package sim

// Maç başlarken takımlar tribünün ortasındaki tünelden çıkıp yerlerine geçer.

const (
	tunnelY    = -46.0 // tünelin içi; sahanın üst çizgisinin gerisinde
	walkRun    = 235.0
	walkFirst  = 0.6  // hakemden sonra ilk oyuncular
	walkGap    = 0.34 // aynı takımdan iki oyuncu arası (sn)
	walkSide   = 17.0 // iki sıranın ortadan uzaklığı
	walkSettle = 0.5  // herkes yerindeyken santradan önceki bekleme
)

// Tunnel oyuncuların sahaya girdiği yerdir: üst çizginin ortası.
var Tunnel = Vec{FieldW / 2, 0}

// entrance sahaya çıkışın durumudur.
type entrance struct {
	seats  [2 * MaxTeam]Vec // oyuncuların santradaki yerleri
	ref    Vec
	age    float64
	ready  float64 // herkes yerine geçeli
	passed [2]bool // atlamak isteyen insanlar
}

// Enter maçı takımların sahaya çıkışıyla başlatır. Ayarlar ve kadrolar
// kurulduktan sonra, ilk Step'ten önce çağrılır; çağrılmazsa maç santrayla açılır.
func (m *Match) Enter() {
	m.Phase, m.Owner, m.entry = Entrance, -1, entrance{ref: m.Ref.Pos}
	for i := range m.Players {
		p := &m.Players[i]
		m.entry.seats[i] = p.Pos
		p.Pos, p.Out, p.Facing = Vec{Tunnel.X - p.Team.Dir()*walkSide, tunnelY}, Gone, Vec{0, 1}
	}
	m.Ref.Pos = Vec{Tunnel.X, tunnelY}
}

// stepEntrance herkesi yerine doğru koşturur; insanların hepsi şut ya da pasa
// basarsa çıkış atlanır.
func (m *Match) stepEntrance(in [2]Input, pressed [2]bool) {
	e := &m.entry
	skip := m.humans > 0
	for h := range m.humans {
		e.passed[h] = e.passed[h] || pressed[h] || in[h].Pass
		skip = skip && e.passed[h]
	}
	e.age += DT
	there := walk(&m.Ref.Pos, &m.Ref.Vel, &m.Ref.Look, e.ref)
	for i := range m.Players {
		p := &m.Players[i]
		if e.age < walkFirst+walkGap*float64(p.Slot) { // kaleci en uzağa gider, ilk o çıkar
			there = false
			continue
		}
		p.Out = OnPitch
		if !walk(&p.Pos, &p.Vel, &p.Facing, e.seats[i]) {
			there = false
		} else {
			p.Facing = turn(p.Facing, Vec{p.Team.Dir(), 0}, turnRate*DT)
		}
	}
	if there {
		e.ready += DT
	}
	if skip || e.ready > walkSettle {
		for i := range m.Players {
			m.Players[i].Out = OnPitch
		}
		m.setupKickoff(Home)
	}
}

// walk bir kişiyi tünelden düz çıkarıp yerine koşturur; vardıysa true döner.
func walk(pos, vel, look *Vec, seat Vec) bool {
	to := seat.Sub(*pos)
	if pos.Y < PlayerR {
		to = Vec{0, 1 + PlayerR - pos.Y}
	} else if to.Len() <= walkRun*DT {
		*pos, *vel = seat, Vec{}
		return true
	}
	*vel = to.Norm().Mul(walkRun)
	*pos = pos.Add(vel.Mul(DT))
	*look = turn(*look, to, turnRate*DT)
	return false
}
