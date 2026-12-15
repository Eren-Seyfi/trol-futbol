package game

import (
	"image/color"
	"math"

	"futbol/sim"
)

// Tribünde sahiplerinin yanında oturan köpekler ve kediler. Taraftarlar gibi
// bir kez çizilip saklanır; boyunlarında takımlarının fuları vardır.

// seatPet bir tribün hayvanının görünüşüdür.
type seatPet struct {
	dog              bool
	fur, dark, chest color.NRGBA
}

var seatPets = [petKinds]seatPet{
	{true, furBrown, furDark, eggShell},
	{false, furOrange, furBrown, eggShell},
	{true, color.NRGBA{232, 206, 160, 255}, color.NRGBA{186, 146, 96, 255}, white},
	{false, color.NRGBA{140, 146, 158, 255}, color.NRGBA{88, 94, 108, 255}, white},
	{true, color.NRGBA{70, 66, 72, 255}, color.NRGBA{40, 38, 44, 255}, white},
	{false, color.NRGBA{58, 56, 66, 255}, color.NRGBA{34, 32, 40, 255}, white},
}

// petEvery koltuktan birinde insan yerine hayvan oturur.
const petEvery = 9

// petSeat ortadan n koltuk uzaktaki hayvanın türüdür; insan oturuyorsa ok
// false'tur. Yerler iki tribünde de aynıdır ki kimse hayvansız kalmasın.
func petSeat(n, row int) (kind int, ok bool) {
	at := max(n, -n) + 4*row
	turn := at/petEvery + row
	if n < 0 { // karşı karşıya aynı hayvan oturmasın
		turn++
	}
	return kindPet + turn%petKinds, at%petEvery == 4
}

// petAct hayvanın o andaki hareketidir: golde ve coşkuda zıplar, yoksa kuyruk
// sallar. Dönen duruş resmin hangisinin basılacağını seçer.
func (w *crowd) petAct(g *Game, t sim.Team, seat int) (lift float64, p pose) {
	now := float64(g.ticks)/60 + float64(hash(seat, 0)%4000)/100
	excited := w.chant > 0 && w.by == t
	if g.match.Phase == sim.GoalScored {
		excited = g.match.LastScorer == t && w.goalAge > int(hash(seat, 1)%25)
	}
	speed := 3.0
	if excited {
		lift, speed = 6*math.Abs(math.Sin(now*8)), 9
		if math.Sin(now*8) > 0 {
			return lift, poseUp
		}
	}
	if math.Sin(now*speed) > 0 {
		return lift, poseOpen
	}
	return lift, poseIdle
}

// seatPet hayvanı patileri (x, y) noktasına gelecek biçimde önden, oturur çizer.
func (c canvas) seatPet(x, y float64, l seatPet, main, trim color.NRGBA, p pose) {
	bar := func(x0, y0, x1, y1, w float64, clr color.NRGBA) { c.capsule(x+x0, y+y0, x+x1, y+y1, w, clr) }
	dot := func(dx, dy, r float64, clr color.NRGBA) { c.circle(x+dx, y+dy, r, clr) }
	wag := 1.0 // kuyruğun yönü
	if p == poseOpen {
		wag = -1
	}
	if l.dog {
		bar(8*wag, -6, 19*wag, -19, 5, l.dark)
	} else {
		bar(8*wag, -4, 17*wag, -10, 4.5, l.dark)
		bar(17*wag, -10, 15*wag, -22, 4.5, l.fur)
	}
	bar(0, -9, 0, -22, 21, l.fur)
	bar(0, -9, 0, -18, 10, l.chest)
	for _, k := range []float64{-1, 1} {
		if p == poseUp { // ön patiler havada
			bar(8*k, -19, 15*k, -31, 6, l.fur)
			dot(15*k, -32, 3.6, l.chest)
		} else {
			bar(5*k, -3, 5*k, -14, 6, l.fur)
			dot(5*k, -2.5, 3.6, l.chest)
		}
		if !l.dog { // sivri kulaklar
			bar(6*k, -44, 9.5*k, -52, 5, l.dark)
			bar(6*k, -43, 8.5*k, -49, 2.4, pink)
		}
	}
	dot(0, -38, 12, l.fur)
	if l.dog {
		for _, k := range []float64{-1, 1} { // sarkık kulaklar
			bar(10.5*k, -44, 13.5*k, -35, 6.5, l.dark)
		}
		dot(0, -33.5, 6.2, l.chest)
		if p == poseUp {
			bar(0, -30, 0, -27, 4, pink) // dil
		}
		dot(0, -36, 2.6, ink)
	} else {
		for _, k := range []float64{-4, 0, 4} { // alnındaki çizgiler
			bar(k, -48, k, -45, 1.8, l.dark)
		}
		for _, k := range []float64{-1, 1} { // bıyıklar
			bar(5*k, -34, 13*k, -35.5, 1, white)
			bar(5*k, -33, 13*k, -31.5, 1, white)
		}
		dot(0, -35, 1.8, pink)
	}
	for _, k := range []float64{-4.6, 4.6} {
		dot(k, -40, 2.8, white)
		dot(k, -40, 1.8, ink)
	}
	bar(-8, -25, 8, -25, 6, main) // fular
	bar(0, -24, 0, -19, 5, main)
	dot(0, -22, 2, trim)
}
