package sim

// Test modunun araçları. Hepsi yalnızca maçın durumunu değiştirir; gerisini
// (skor, düdük, sevinç, santra) bir sonraki Step her zamanki kurallarla yapar.
// Top oyunda değilken iş yapmaz ve false dönerler.

// ForceGoal topu t takımının gol atacağı kalenin çizgisine koyar.
func (m *Match) ForceGoal(t Team) bool {
	if m.Phase != Playing {
		return false
	}
	m.Owner, m.passTo = -1, -1
	m.resetCharge()
	goal := t.TargetGoal()
	m.Ball = Ball{Pos: goal.Add(Vec{t.Dir() * (BallR - 1), 0}), Vel: Vec{t.Dir() * 400, 0}}
	return true
}

// EndHalf devrenin süresini bitirir.
func (m *Match) EndHalf() bool {
	if m.Phase != Playing {
		return false
	}
	m.Clock = m.HalfLength
	return true
}

// GiveBall topu t takımında insanın yönettiği oyuncunun ayağına koyar.
func (m *Match) GiveBall(t Team) bool {
	i := m.Controlled[t]
	if m.Phase != Playing || i < 0 {
		return false
	}
	m.take(i)
	p := &m.Players[i]
	p.Stun, p.kickCD = 0, 0
	m.Ball = Ball{Pos: p.Pos.Add(p.Facing.Mul(PlayerR + BallR + 3))}
	return true
}

// freeze durdurulmuş takımları yerinde tutar; toplarını da bırakırlar.
func (m *Match) freeze() {
	for i := range m.Players {
		p := &m.Players[i]
		if !m.Frozen[p.Team] {
			continue
		}
		p.Stun, p.Lunge = 2*DT, 0
		if m.Owner == i {
			m.Owner, m.holdTime = -1, 0
			m.resetCharge()
		}
	}
}
