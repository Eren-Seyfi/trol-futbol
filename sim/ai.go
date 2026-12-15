package sim

import "math"

// Difficulty rakibin zorluğudur.
type Difficulty int

const (
	Easy Difficulty = iota
	Normal
	Hard
)

type skill struct {
	speed    float64 // hız çarpanı
	think    float64 // kararlar arası süre (sn)
	tackle   float64 // saniyedeki top kapma denemesi eğilimi
	aimError float64 // şutta en fazla sapma (piksel)
	save     float64 // kalecinin tutabildiği en hızlı top
	keeper   float64 // kalecinin hız oranı
	react    float64 // kalecinin şuta tepki süresi (sn)
}

var skills = [3]skill{
	Easy:   {speed: 0.90, think: 0.42, tackle: 2.2, aimError: 65, save: 620, keeper: 0.85, react: 0.17},
	Normal: {speed: 0.98, think: 0.26, tackle: 3.5, aimError: 40, save: 720, keeper: 1.00, react: 0.13},
	Hard:   {speed: 1.03, think: 0.16, tackle: 4.5, aimError: 22, save: 780, keeper: 1.05, react: 0.11},
}

const keeperHold = 0.9 // kalecinin topu elinde tutma süresi

func toField(t Team, rel Vec) Vec {
	if t == Away {
		rel = Vec{1 - rel.X, 1 - rel.Y}
	}
	return Vec{rel.X * FieldW, rel.Y * FieldH}
}

func (m *Match) runAI() {
	for t := Home; t <= Away; t++ {
		chaser := m.chaser(t)
		for s := range m.Rules.Players {
			i := m.index(t, s)
			switch {
			case m.Players[i].Out != OnPitch:
				// atıldı
			case s == 0:
				m.keeperAI(i)
			case i == m.Controlled[t]:
				// insan yönetiyor
			case i == m.Owner:
				m.carrierAI(i)
			case i == chaser:
				m.chaseAI(i)
			default:
				m.positionAI(i)
			}
		}
	}
}

// chaser topa basacak oyuncuyu seçer; takım top sahibiyse -1.
func (m *Match) chaser(t Team) int {
	if m.Owner >= 0 && (m.Players[m.Owner].Team == t || m.Players[m.Owner].Keeper()) {
		return -1
	}
	if m.Controlled[t] >= 0 {
		return -1 // presi insan yapar
	}
	if m.passTo >= 0 && m.Players[m.passTo].Team == t {
		return m.passTo
	}
	return m.nearest(t, m.Ball.future(0.3), -1)
}

// seek oyuncuyu hedefe yöneltir; yaklaşınca yavaşlatır.
func (m *Match) seek(i int, target Vec, sprint bool) {
	p := &m.Players[i]
	d := target.Sub(p.Pos)
	if d.Len() < 4 {
		return
	}
	p.want = d.Mul(1.0 / 30).Limit(1)
	p.sprint = sprint && d.Len() > 60 && p.Stamina > 0.15
}

func (m *Match) intercept(p *Player) Vec {
	return m.Ball.future(clamp(p.Pos.Dist(m.Ball.Pos)/260, 0, 0.9))
}

func (m *Match) chaseAI(i int) {
	p := &m.Players[i]
	if m.Owner < 0 {
		// Yavaşlamadan topun üstüne koş.
		p.want = m.intercept(p).Sub(p.Pos).Norm()
		p.sprint = p.Stamina > 0.15
		if m.DogHasBall() && p.Pos.Dist(m.Ball.Pos) < 50 && m.rng.Float64() < 0.45*DT {
			m.lunge(p, m.Ball.Pos.Sub(p.Pos))
		}
		return
	}
	// Top ile kendi kalesi arasına girerek bas.
	ball := m.Ball.Pos
	target := ball.Add(p.Team.OwnGoal().Sub(ball).Norm().Mul(18))
	m.seek(i, target, true)
	if p.Pos.Dist(ball) < 55 && m.rng.Float64() < m.skills[p.Team].tackle*DT {
		m.lunge(p, ball.Sub(p.Pos))
	}
}

func (m *Match) positionAI(i int) {
	p := &m.Players[i]
	target := toField(p.Team, m.spot(p.Team, p.Slot))
	target.X += (m.Ball.Pos.X - FieldW/2) * 0.55
	target.Y += (m.Ball.Pos.Y - FieldH/2) * 0.3
	if m.Owner >= 0 && m.Players[m.Owner].Team == p.Team {
		target.X += p.Team.Dir() * 80 // hücumda öne çık
	} else if o := m.nearest(p.Team.Other(), target, m.Owner); o >= 0 && m.Players[o].Pos.Dist(target) < 150 {
		// Savunmada bölgendeki rakibi kaleyle arasına girerek tut.
		op := m.Players[o].Pos
		target = target.Lerp(op.Add(p.Team.OwnGoal().Sub(op).Norm().Mul(45)), 0.6)
	}
	target.X = clamp(target.X, 70, FieldW-70)
	target.Y = clamp(target.Y, 40, FieldH-40)
	m.seek(i, target, p.Pos.Dist(target) > 160)
}

func (m *Match) carrierAI(i int) {
	p := &m.Players[i]
	goal := p.Team.TargetGoal()
	if p.think <= 0 {
		p.think = m.skills[p.Team].think
		mate, open, gain := m.bestPass(i)
		sit := Situation{
			GoalDist: p.Pos.Dist(goal),
			ShotOpen: m.shotOpen(p),
			Pressure: m.pressure(p),
			PassOpen: open,
			PassGain: gain,
		}
		switch d := Decide(sit); {
		case d == Shoot:
			m.aiShoot(i)
			return
		case d == Pass && mate >= 0:
			m.passBall(i, mate)
			return
		}
	}
	// Kaleye sür, önündeki rakibin etrafından dolan.
	dir := goal.Sub(p.Pos).Norm()
	for s := 1; s < m.Rules.Players; s++ {
		to := m.Players[m.index(p.Team.Other(), s)].Pos.Sub(p.Pos)
		if d := to.Len(); d < 110 && to.Dot(dir) > 0 {
			side := Vec{-dir.Y, dir.X}
			if to.Dot(side) > 0 {
				side = side.Mul(-1)
			}
			dir = dir.Add(side.Mul(1.1 * (1 - d/110)))
		}
	}
	// Kenar çizgisine sıkışma.
	if p.Pos.Y < 50 {
		dir.Y += 0.6
	} else if p.Pos.Y > FieldH-50 {
		dir.Y -= 0.6
	}
	p.want = dir.Norm()
	p.sprint = p.Stamina > 0.4
}

func (m *Match) pressure(p *Player) float64 {
	return m.Players[m.nearest(p.Team.Other(), p.Pos, -1)].Pos.Dist(p.Pos)
}

func (m *Match) shotOpen(p *Player) float64 {
	d := math.Inf(1)
	for s := 1; s < m.Rules.Players; s++ {
		d = min(d, SegDist(m.Players[m.index(p.Team.Other(), s)].Pos, m.Ball.Pos, p.Team.TargetGoal()))
	}
	return clamp(d/40, 0, 1)
}

// bestPass en iyi pas seçeneğini, açıklığını ve ilerleme kazancını döndürür.
func (m *Match) bestPass(i int) (mate int, open, gain float64) {
	p := &m.Players[i]
	goal := p.Team.TargetGoal()
	mate = -1
	best := math.Inf(-1)
	for s := 1; s < m.Rules.Players; s++ {
		j := m.index(p.Team, s)
		to := m.Players[j].Pos
		if d := to.Dist(p.Pos); j == i || d < 70 || d > 620 || m.Players[j].Out != OnPitch {
			continue
		}
		o := m.openness(p.Team, p.Pos, to)
		g := p.Pos.Dist(goal) - to.Dist(goal)
		if score := o + g/500; score > best {
			best, mate, open, gain = score, j, o, g
		}
	}
	return mate, open, gain
}

func (m *Match) aiShoot(i int) {
	p := &m.Players[i]
	goal := p.Team.TargetGoal()
	keeper := &m.Players[m.index(p.Team.Other(), 0)]
	corner := GoalHalf - 20 // kalecinin uzağındaki köşe
	if keeper.Pos.Y > goal.Y {
		corner = -corner
	}
	y := goal.Y + corner + (m.rng.Float64()*2-1)*m.skills[p.Team].aimError*p.aim
	m.kick(i, Vec{goal.X, y}.Sub(m.Ball.Pos), (680+m.rng.Float64()*240)*p.shot)
}

func (m *Match) keeperAI(i int) {
	p := &m.Players[i]
	if m.Owner == i {
		p.Facing = Vec{p.Team.Dir(), 0}
		if m.holdTime += DT; m.holdTime >= keeperHold {
			if mate, _, _ := m.bestPass(i); mate >= 0 {
				m.passBall(i, mate)
			} else {
				m.kick(i, p.Facing, passMax)
			}
		}
		return
	}
	goal := p.Team.OwnGoal()
	ball := m.Ball.Pos
	k := m.skills[p.Team].keeper * p.keeper

	// Ceza alanındaki sahipsiz ve yavaş topu al.
	if m.Owner < 0 && ball.Dist(goal) < 170 && m.Ball.Vel.Len() < 260 {
		rival := m.Players[m.nearest(p.Team.Other(), ball, -1)].Pos.Dist(ball)
		if p.Pos.Dist(ball) < rival {
			p.want, p.sprint = ball.Sub(p.Pos).Norm(), true
			return
		}
	}

	// Açıyı kapat: kale ortası ile top arasındaki doğru üzerinde dur.
	out := clamp(ball.Dist(goal)*0.14, 22, 60)
	target := goal.Add(ball.Sub(goal).Norm().Mul(out))
	// Kaleye gelen şutta, tepki süresi dolunca topun varacağı noktaya git.
	if v := m.Ball.Vel; m.Owner < 0 && v.X*p.Team.Dir() < -200 {
		if m.sinceKick < m.skills[p.Team].react*p.react {
			return
		}
		target.Y = ball.Y + v.Y/v.X*(p.Pos.X-ball.X)
	}
	target.X = clamp(target.X, 20, FieldW-20)
	target.Y = clamp(target.Y, GoalTop-5, GoalBot+5)
	m.seek(i, target, false)
	p.want = p.want.Mul(k)
	// Yüzü hep topa dönük kalsın.
	if f := ball.Sub(p.Pos).Norm(); f != (Vec{}) {
		p.Facing = f
	}
}
