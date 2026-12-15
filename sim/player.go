package sim

// Team takımı belirtir. Home sağa, Away sola hücum eder.
type Team int

const (
	Home Team = iota
	Away
)

func (t Team) Other() Team { return 1 - t }

// Dir takımın hücum yönüdür (+1 sağ, -1 sol).
func (t Team) Dir() float64 {
	if t == Home {
		return 1
	}
	return -1
}

// TargetGoal takımın gol atmaya çalıştığı kalenin ortasıdır.
func (t Team) TargetGoal() Vec {
	if t == Home {
		return Vec{FieldW, FieldH / 2}
	}
	return Vec{0, FieldH / 2}
}

func (t Team) OwnGoal() Vec { return t.Other().TargetGoal() }

const (
	TeamSize = 5 // kadronun ve varsayılan maçın kişi sayısı
	PlayerR  = 14.0

	runSpeed    = 190.0
	sprintSpeed = 268.0
	lungeSpeed  = 400.0
	accel       = 1500.0
	turnRate    = 14.0 // radyan/sn

	staminaDrain = 0.32
	staminaRegen = 0.16

	lungeTime     = 0.2
	missStun      = 0.35
	stolenStun    = 0.45
	tackleRecover = 0.9
)

// Player sahadaki bir oyuncudur. Slot 0 kalecidir.
type Player struct {
	Pos, Vel, Facing Vec
	Team             Team
	Slot             int
	Stamina          float64 // 0..1
	Stun             float64 // >0 iken hareket edemez
	Lunge            float64 // >0 iken top kapmak için atılıyor
	Down             float64 // trol modu: >0 iken yerde baygın
	Hurt             float64 // trol modu: >0 iken sakat, yavaş koşar

	Who    int      // kadrodaki sırası; yedek girince değişir
	Out    Presence // sahada mı, atıldı mı
	Yellow int      // gördüğü sarı kartlar
	exile  float64  // atılalı geçen süre

	kickCD, tackleCD float64
	think            float64 // yapay zekânın bir sonraki kararına kalan süre
	want             Vec     // istenen hareket, uzunluğu 0..1
	sprint           bool
	speedMul         float64

	safe, dodge, trickCD float64 // trol modu sayaçları
	foul                 bool    // bu hamle tekme

	talent
}

func (p *Player) Keeper() bool { return p.Slot == 0 }

// away pos'a uzaklıktır; yerde yatan oyuncu uzak, atılan en uzak sayılır.
func (p *Player) away(pos Vec) float64 {
	d := p.Pos.Dist(pos)
	if p.Down > 0 {
		d += FieldW + FieldH
	}
	if p.Out != OnPitch {
		d += 3 * (FieldW + FieldH)
	}
	return d
}

func (p *Player) canPlay() bool { return p.Stun <= 0 && p.kickCD <= 0 && p.Out == OnPitch }

func (p *Player) tickTimers(dt float64) {
	for _, t := range []*float64{&p.Stun, &p.kickCD, &p.tackleCD, &p.think} {
		*t = max(0, *t-dt)
	}
	if p.Lunge > 0 {
		p.Lunge -= dt
		if p.Lunge <= 0 { // topu kapamadı
			p.Lunge, p.Stun = 0, missStun
		}
	}
}

func (p *Player) move(dt float64, hasBall bool) {
	if p.Stun > 0 {
		p.want = Vec{}
	}
	p.want = p.want.Limit(1)
	if p.Lunge > 0 {
		p.Vel = p.Facing.Mul(lungeSpeed)
	} else {
		speed := runSpeed
		if p.sprint && p.Stamina > 0 && p.want.Len() > 0.1 {
			speed = sprintSpeed * p.talent.sprint
			p.Stamina = max(0, p.Stamina-staminaDrain*p.drain*dt)
		} else {
			p.Stamina = min(1, p.Stamina+staminaRegen*dt)
		}
		if hasBall {
			speed *= p.carry
		}
		if p.Hurt > 0 {
			speed *= hurtSpeed
		}
		target := p.want.Mul(speed * p.speedMul)
		p.Vel = p.Vel.Add(target.Sub(p.Vel).Limit(accel * dt))
		if p.want.Len() > 0.1 {
			p.Facing = turn(p.Facing, p.want, turnRate*dt)
		}
	}
	p.Pos = p.Pos.Add(p.Vel.Mul(dt))
	p.clampToField()
}

func (p *Player) clampToField() {
	p.Pos.X = clamp(p.Pos.X, PlayerR, FieldW-PlayerR)
	p.Pos.Y = clamp(p.Pos.Y, PlayerR, FieldH-PlayerR)
}

// startLunge top kapma hamlesini dir yönünde başlatır; başlayabildiyse true döner.
func (p *Player) startLunge(dir Vec) bool {
	if p.tackleCD > 0 || p.Stun > 0 || p.Lunge > 0 {
		return false
	}
	if d := dir.Norm(); d != (Vec{}) {
		p.Facing = d
	}
	p.Lunge, p.tackleCD = lungeTime, tackleRecover*p.recover
	return true
}
