package sim

import "math"

const (
	FieldW    = 1120.0
	FieldH    = 600.0
	GoalHalf  = 80.0 // kale ağzının yarısı
	GoalDepth = 38.0
	GoalTop   = FieldH/2 - GoalHalf
	GoalBot   = FieldH/2 + GoalHalf

	BallR = 7.0
	PostR = 5.0

	friction   = 0.9 // v' = -friction * v
	wallBounce = 0.7
	ballSteps  = 4 // hızlı top direği atlamasın diye alt adım sayısı
)

// Ball sahadaki toptur.
type Ball struct {
	Pos, Vel Vec

	// Son step çağrısındaki en sert direk ve duvar çarpmasının hızı.
	postHit, wallHit float64
}

// Posts dört direğin merkezleridir.
var Posts = [4]Vec{{0, GoalTop}, {0, GoalBot}, {FieldW, GoalTop}, {FieldW, GoalBot}}

// step topu dt saniye ilerletir. Kale çizgisini tamamen geçerse golü atan
// takımı ve true döndürür.
func (b *Ball) step(dt float64) (Team, bool) {
	b.Vel = b.Vel.Mul(math.Exp(-friction * dt))
	if b.Vel.Len() < 4 {
		b.Vel = Vec{}
	}
	b.postHit, b.wallHit = 0, 0
	h := dt / ballSteps
	for range ballSteps {
		b.Pos = b.Pos.Add(b.Vel.Mul(h))
		b.hitPosts()
		b.hitWalls()
		if b.Pos.X < -BallR {
			return Away, true
		}
		if b.Pos.X > FieldW+BallR {
			return Home, true
		}
	}
	return 0, false
}

func (b *Ball) hitPosts() {
	for _, p := range Posts {
		d := b.Pos.Sub(p)
		if d.Len() >= BallR+PostR {
			continue
		}
		n := d.Norm()
		if n == (Vec{}) {
			n = Vec{1, 0}
		}
		b.Pos = p.Add(n.Mul(BallR + PostR))
		if vn := b.Vel.Dot(n); vn < 0 {
			b.postHit = max(b.postHit, -vn)
			b.Vel = b.Vel.Sub(n.Mul(vn * (1 + wallBounce)))
		}
	}
}

func (b *Ball) hitWalls() {
	bounce := func(pos, vel *float64, lo, hi float64) {
		if *pos < lo || *pos > hi {
			b.wallHit = max(b.wallHit, math.Abs(*vel))
		}
		if *pos < lo {
			*pos, *vel = lo, math.Abs(*vel)*wallBounce
		} else if *pos > hi {
			*pos, *vel = hi, -math.Abs(*vel)*wallBounce
		}
	}
	inMouth := b.Pos.Y > GoalTop && b.Pos.Y < GoalBot
	if inMouth {
		// Çizgiyi geçen top artık kalenin yan ağlarıyla sınırlıdır.
		if b.Pos.X < 0 || b.Pos.X > FieldW {
			bounce(&b.Pos.Y, &b.Vel.Y, GoalTop+BallR, GoalBot-BallR)
		}
		return
	}
	bounce(&b.Pos.X, &b.Vel.X, BallR, FieldW-BallR)
	bounce(&b.Pos.Y, &b.Vel.Y, BallR, FieldH-BallR)
}

// settleInNet golden sonra topu ağların içinde yavaşlatır.
func (b *Ball) settleInNet(dt float64) {
	b.Vel = b.Vel.Mul(math.Exp(-5 * dt))
	b.Pos = b.Pos.Add(b.Vel.Mul(dt))
	b.Pos.Y = clamp(b.Pos.Y, GoalTop+BallR, GoalBot-BallR)
	if b.Pos.X < FieldW/2 {
		b.Pos.X = clamp(b.Pos.X, -GoalDepth+BallR, -BallR)
	} else {
		b.Pos.X = clamp(b.Pos.X, FieldW+BallR, FieldW+GoalDepth-BallR)
	}
}

// future topun t saniye sonra (engelsiz) nerede olacağını tahmin eder.
func (b *Ball) future(t float64) Vec {
	p := b.Pos.Add(b.Vel.Mul((1 - math.Exp(-friction*t)) / friction))
	return Vec{clamp(p.X, BallR, FieldW-BallR), clamp(p.Y, BallR, FieldH-BallR)}
}
