// Package sim, futbol maçının kurallarını, fiziğini ve yapay zekâsını içerir.
// Çizim kütüphanesine bağımlı değildir; pencere açmadan test edilebilir.
package sim

import "math"

// Vec iki boyutlu bir vektördür. Birim: piksel (saha koordinatları).
type Vec struct{ X, Y float64 }

func (a Vec) Add(b Vec) Vec             { return Vec{a.X + b.X, a.Y + b.Y} }
func (a Vec) Sub(b Vec) Vec             { return Vec{a.X - b.X, a.Y - b.Y} }
func (a Vec) Mul(k float64) Vec         { return Vec{a.X * k, a.Y * k} }
func (a Vec) Dot(b Vec) float64         { return a.X*b.X + a.Y*b.Y }
func (a Vec) Len() float64              { return math.Hypot(a.X, a.Y) }
func (a Vec) Dist(b Vec) float64        { return a.Sub(b).Len() }
func (a Vec) Lerp(b Vec, t float64) Vec { return a.Add(b.Sub(a).Mul(t)) }

// Norm birim vektörü döndürür; sıfır vektör için sıfır döner (NaN üretmez).
func (a Vec) Norm() Vec {
	l := a.Len()
	if l < 1e-9 {
		return Vec{}
	}
	return a.Mul(1 / l)
}

// Limit vektörün uzunluğunu en fazla max yapar.
func (a Vec) Limit(max float64) Vec {
	if l := a.Len(); l > max {
		return a.Mul(max / l)
	}
	return a
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// SegDist, p noktasının a-b doğru parçasına uzaklığıdır.
func SegDist(p, a, b Vec) float64 {
	ab := b.Sub(a)
	l2 := ab.Dot(ab)
	if l2 < 1e-9 {
		return p.Dist(a)
	}
	t := clamp(p.Sub(a).Dot(ab)/l2, 0, 1)
	return p.Dist(a.Add(ab.Mul(t)))
}

// turn, from yönünü to yönüne doğru en fazla maxAngle radyan döndürür.
// Turn from yönünü to'ya doğru en çok maxAngle radyan döndürür.
func Turn(from, to Vec, maxAngle float64) Vec { return turn(from, to, maxAngle) }

func turn(from, to Vec, maxAngle float64) Vec {
	diff := math.Atan2(from.X*to.Y-from.Y*to.X, from.Dot(to))
	s, c := math.Sincos(clamp(diff, -maxAngle, maxAngle))
	return Vec{from.X*c - from.Y*s, from.X*s + from.Y*c}.Norm()
}
