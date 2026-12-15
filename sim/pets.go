package sim

import "math"

// Trol modunda sahaya köpek ve kedi de girer. Her biri geldiği tribünün
// takımı için çalışır: köpek topu rakip kaleye götürür, kedi rakiplerin aklını alır.

const (
	dogRun   = 290.0
	dogCarry = 240.0 // topla yavaşlar: depar atan yetişip kurtarabilir
	dogReach = 24.0
	catRun   = 135.0
	charm    = 1.1 // kediyi seven oyuncu bu süre durur
)

// DogHasBall topun köpeğin ağzında olduğunu söyler.
func (m *Match) DogHasBall() bool {
	d := &m.Runners[DogSlot]
	return d.Kind == StrayDog && d.Caught
}

func (m *Match) stepPets() {
	dog, cat := &m.Runners[DogSlot], &m.Runners[CatSlot]
	if dog.Kind == StrayDog {
		m.stepDog(dog)
	}
	if cat.Kind == StrayCat {
		m.stepCat(cat)
	}
}

// stepDog köpeği oynatır: topu kovalar, kapınca Team'in hücum ettiği kaleye
// koşar. Golden sonra ya da topu kaptırınca tribüne döner.
func (m *Match) stepDog(d *Runner) {
	d.life, d.kickCD = d.life-DT, max(0, d.kickCD-DT)
	if m.Phase == GoalScored && d.Caught {
		// Ağların içinde topun başında zıplar.
		d.run(m.Ball.Pos.Add(Vec{12 * math.Sin(12*d.life), 14 * math.Cos(9*d.life)}), 120)
		return
	}
	if d.Caught {
		goal := d.Team.TargetGoal()
		to := Vec{goal.X + d.Team.Dir()*30, goal.Y}
		if out := math.Abs(goal.X - d.Pos.X); out > 70 { // önce kalenin önüne, yalpalayarak
			to = Vec{goal.X - d.Team.Dir()*55, goal.Y + 50*math.Sin(4*d.life)*min(1, out/300)}
		}
		d.run(to, dogCarry)
		return
	}
	if d.life <= 0 || m.Phase != Playing {
		d.run(Vec{d.Pos.X, 2 * standY}, dogRun)
		if d.Pos.Y < standY {
			*d = Runner{}
		}
		return
	}
	d.run(m.Ball.future(min(0.5, d.Pos.Dist(m.Ball.Pos)/400)), dogRun)
	inHands := m.Owner >= 0 && m.Players[m.Owner].Keeper()
	if d.kickCD > 0 || inHands || d.Pos.Dist(m.Ball.Pos) > dogReach {
		return
	}
	if m.Owner >= 0 {
		m.Players[m.Owner].Stun = stolenStun
	}
	m.Owner, m.passTo, m.holdTime = -1, -1, 0
	m.resetCharge()
	d.Caught = true
	m.emit(EvBark, 1)
}

// dogBall köpeğin taşıdığı topu oynatır. Kayarak dalan oyuncu ya da
// kaleci şansı yaver giderse topu kurtarır; köpek çoğunu atlatır.
func (m *Match) dogBall() {
	d := &m.Runners[DogSlot]
	for i := range m.Players {
		p := &m.Players[i]
		near := p.Pos.Dist(d.Pos)
		tackled := p.Lunge > 0 && near < stealDist+p.reach
		saved := false
		switch {
		case d.kickCD > 0: // az önce birini atlattı
		case p.Keeper() && near < 34 && p.canPlay():
			if saved = m.rng.Float64() < 0.2; !saved {
				d.kickCD = 1.5
				m.knock(i, 0.8) // kaleciyi de çalımladı
			}
		case !p.Keeper() && tackled:
			if saved = m.rng.Float64() < 0.4; !saved {
				d.kickCD = 0.6
			}
		}
		if saved {
			d.Caught, d.life = false, 0
			m.emit(EvSteal, 1)
			m.take(i)
			return
		}
	}
	dir := d.Vel.Norm()
	if dir == (Vec{}) {
		dir = Vec{d.Team.Dir(), 0}
	}
	m.Ball.Vel = d.Vel.Add(d.Pos.Add(dir.Mul(17)).Sub(m.Ball.Pos).Mul(14)).Limit(700)
}

// stepCat kediyi gezdirir: topa pati atar, yanından geçen rakip durup sever.
func (m *Match) stepCat(c *Runner) {
	c.life, c.kickCD = c.life-DT, max(0, c.kickCD-DT)
	if c.life <= 0 || m.Phase != Playing {
		c.run(Vec{c.Pos.X, 2 * standY}, catRun*1.4)
	} else {
		if c.kickCD <= 0 {
			c.target = m.quarry(c.Team)
		} else if c.Pos.Dist(c.target) < 20 {
			c.target = Vec{80 + (FieldW-160)*m.rng.Float64(), 60 + (FieldH-120)*m.rng.Float64()}
		}
		c.run(c.target, catRun)
	}
	if c.Pos.Y < standY && c.life < 12 {
		*c = Runner{}
		return
	}
	if m.Phase != Playing || c.kickCD > 0 {
		return
	}
	for i := range m.Players {
		p := &m.Players[i]
		if p.Team == c.Team || p.Keeper() || p.Out != OnPitch || p.Down > 0 || p.Lunge > 0 || p.Pos.Dist(c.Pos) > PlayerR+14 {
			continue
		}
		p.Stun = max(p.Stun, charm)
		if m.Owner == i {
			m.Owner = -1
			m.resetCharge()
		}
		m.paw(c)
		return
	}
	if m.Owner < 0 && c.Pos.Dist(m.Ball.Pos) < 20 {
		m.punt(c.Team, 260)
		m.paw(c)
	}
}

func (m *Match) paw(c *Runner) {
	c.kickCD, c.target = 4.5, c.Pos
	m.emit(EvMeow, 1)
}
