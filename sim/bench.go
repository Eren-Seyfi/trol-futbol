package sim

const (
	// BenchSize kulübedeki yedek sayısıdır.
	BenchSize = 3
	// SquadSize maç kadrosudur: en kalabalık takım ve yedekleri.
	SquadSize = MaxTeam + BenchSize
)

// Reserve kulübedeki oyuncudur.
type Reserve struct {
	Who  int  // kadrodaki sırası (Lineup.Sheets)
	Used bool // oyundan çıktı ya da atıldı; bir daha giremez
}

// Presence oyuncunun sahada olup olmadığıdır.
type Presence int

const (
	OnPitch Presence = iota
	Leaving          // kırmızı kart gördü, yürüyerek çıkıyor
	Gone             // sahada yok
	presences
)

// Gate yedeklerin sahaya girdiği yerdir: alt çizgide, takımın kulübesinin önü.
func (t Team) Gate() Vec {
	x := 0.17
	if t == Away {
		x = 1 - x
	}
	return Vec{x * FieldW, FieldH - PlayerR}
}

// fillBench sahada olmayan ilk oyuncuları kulübeye oturtur.
func (m *Match) fillBench(t Team) {
	playing := map[int]bool{}
	for s := range m.Rules.Players {
		playing[m.Players[m.index(t, s)].Who] = true
	}
	n := 0
	for who := 0; who < SquadSize && n < BenchSize; who++ {
		if !playing[who] {
			m.Bench[t][n] = Reserve{Who: who}
			n++
		}
	}
}

// dress i yerindeki oyuncuya who'nun özelliklerini verir.
func (m *Match) dress(i, who int) {
	p := &m.Players[i]
	p.Who, p.talent = who, m.sheets[p.Team][who].talent()
	p.speedMul = m.skills[p.Team].speed * p.talent.speed
}

// Reserves takımın henüz girmemiş yedek sayısıdır.
func (m *Match) Reserves(t Team) int {
	n := 0
	for _, r := range m.Bench[t] {
		if !r.Used {
			n++
		}
	}
	return n
}

// bringOn i yerine sıradaki yedeği sokar; yedek yoksa false döner.
func (m *Match) bringOn(i int) bool {
	p := &m.Players[i]
	for k := range m.Bench[p.Team] {
		r := &m.Bench[p.Team][k]
		if r.Used {
			continue
		}
		out := p.Who
		m.dress(i, r.Who)
		*r = Reserve{Who: out, Used: true}
		p.enter()
		m.emit(EvSub, 1)
		return true
	}
	return false
}

// enter oyuncuyu dinç olarak kulübenin önüne koyar.
func (p *Player) enter() {
	p.Pos, p.Vel, p.Facing = p.Team.Gate(), Vec{}, Vec{0, -1}
	p.Stamina, p.Stun, p.Down, p.Hurt, p.Lunge = 1, 0, 0, 0, 0
	p.Yellow, p.Out, p.foul, p.trickCD, p.safe = 0, OnPitch, false, 1, 0
}

// substitute t takımında bir değişiklik yapar: önce sakat oyuncu, yoksa
// insanın yönettiği çıkar. Top ayağındaki oyuncu değişmez.
func (m *Match) substitute(t Team) bool {
	who := m.Controlled[t]
	for s := 1; s < m.Rules.Players; s++ { // kalecinin yedeği yok, kendi iyileşir
		if i := m.index(t, s); m.Players[i].Hurt > 0 && m.Players[i].Out == OnPitch && i != m.Owner {
			who = i
			break
		}
	}
	if who < 0 || who == m.Owner || m.Players[who].Out != OnPitch {
		return false
	}
	if m.passTo == who {
		m.passTo = -1
	}
	return m.bringOn(who)
}

// sendOff kırmızı kart gören oyuncuyu kulübeye yürütür.
func (m *Match) sendOff(i int) {
	p := &m.Players[i]
	p.Out, p.Stun, p.Down, p.Lunge, p.foul = Leaving, 0, 0, 0, false
	if m.Owner == i {
		m.Owner, m.holdTime = -1, 0
	}
	if m.passTo == i {
		m.passTo = -1
	}
}

// alone takımda i'den başka sahada oyuncu (kaleci hariç) kalmadığını söyler.
func (m *Match) alone(i int) bool {
	t := m.Players[i].Team
	for s := 1; s < m.Rules.Players; s++ {
		if j := m.index(t, s); j != i && m.Players[j].Out == OnPitch {
			return false
		}
	}
	return true
}

// stepBench atılanları çıkarır, yerlerine yedek sokar. Yedek kalmadıysa takım
// eksik oynar; sahada kimse kalmayacaksa atılan oyuncu bir süre sonra döner.
func (m *Match) stepBench() {
	for i := range m.Players {
		p := &m.Players[i]
		switch p.Out {
		case Leaving:
			to := p.Team.Gate().Sub(p.Pos)
			if to.Len() < 10 {
				p.Out, p.exile, p.Vel = Gone, 0, Vec{}
				p.Pos = p.Team.Gate().Add(Vec{0, 60})
				continue
			}
			p.Facing = turn(p.Facing, to, turnRate*DT)
			p.Vel = to.Norm().Mul(exitRun)
			p.Pos = p.Pos.Add(p.Vel.Mul(DT))
		case Gone:
			p.exile += DT
			if p.exile > exile && m.bringOn(i) {
				continue
			}
			if p.exile > longExile && m.alone(i) {
				p.enter()
			}
		case OnPitch:
			// Yapay zekâ sakat oyuncusunu ara sıra değiştirir; yedeğini hemen bitirmez.
			if !p.Keeper() && p.Hurt > hurtTime/3 && p.Down <= 0 && i != m.Owner && m.Controlled[p.Team] < 0 && m.rng.Float64() < 0.06*DT {
				m.bringOn(i)
			}
		}
	}
}

// returnAll santradan önce atılanların yerini doldurur. Yedeği olmayanlar
// dışarıda kalır; takım kalecisiyle baş başa kalmaz.
func (m *Match) returnAll() {
	for i := range m.Players {
		p := &m.Players[i]
		if p.Out == OnPitch || m.bringOn(i) {
			continue
		}
		if m.alone(i) {
			p.enter()
			continue
		}
		p.Out, p.Pos, p.Vel = Gone, p.Team.Gate().Add(Vec{0, 60}), Vec{}
	}
}
