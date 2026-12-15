package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// emoji taraftarın yüzüdür. Yazı tipinde emoji olmadığı için çizilir; böylece
// her cihazda aynı görünür.
type emoji int

const (
	emojiHappy emoji = iota
	emojiLaugh
	emojiLove
	emojiAngry
	emojiCry
	emojiShock
	emojiCount = iota
)

// emojiPx saklanan resmin boyudur; çizerken küçültülür.
const emojiPx = 64

var emojiCache [emojiCount]*ebiten.Image

// emoji merkezi (x, y), yarıçapı r olan yüzü basar.
func (c canvas) emoji(e emoji, x, y, r float64) {
	if r <= 0 {
		return
	}
	if emojiCache[e] == nil {
		img := ebiten.NewImage(emojiPx, emojiPx)
		canvas{img, view{scale: emojiPx / 24.0}}.paintEmoji(e)
		emojiCache[e] = img
	}
	px, py := c.xy(x-r, y-r)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(2*r*c.scale/emojiPx, 2*r*c.scale/emojiPx)
	op.GeoM.Translate(float64(px), float64(py))
	c.img.DrawImage(emojiCache[e], op)
}

// paintEmoji yüzü 24x24'lük alana çizer.
func (c canvas) paintEmoji(e emoji) {
	face, dark := color.NRGBA{255, 214, 74, 255}, color.NRGBA{70, 42, 16, 255}
	red, blue := color.NRGBA{226, 46, 60, 255}, color.NRGBA{84, 172, 255, 255}
	if e == emojiAngry {
		face = color.NRGBA{244, 92, 60, 255}
	}
	c.circle(12, 12, 11.6, dark)
	c.circle(12, 12, 10.5, face)
	// curve ağızdır: bend artıysa güler, eksiyse somurtur.
	curve := func(y, half, bend float64) {
		at := func(k float64) (float64, float64) { return 12 + half*k, y - bend*k*k }
		for i := range 8 {
			ax, ay := at(float64(i)/4 - 1)
			bx, by := at(float64(i+1)/4 - 1)
			c.capsule(ax, ay, bx, by, 1.8, dark)
		}
	}
	for _, s := range []float64{-1, 1} {
		x := 12 + 4*s
		switch e {
		case emojiLaugh: // kısık gözler
			c.capsule(x-2, 10, x, 8, 1.6, dark)
			c.capsule(x, 8, x+2, 10, 1.6, dark)
		case emojiLove:
			c.circle(x-1.3, 8, 1.9, red)
			c.circle(x+1.3, 8, 1.9, red)
			c.capsule(x-2, 9, x, 11.3, 1.6, red)
			c.capsule(x+2, 9, x, 11.3, 1.6, red)
			c.circle(x, 9.2, 1.6, red)
		case emojiAngry:
			c.circle(x, 10.5, 1.7, dark)
			c.capsule(x+2*s, 6, x-2*s, 8.4, 1.8, dark)
		case emojiShock:
			c.circle(x, 9, 2.4, white)
			c.circle(x, 9, 1.2, dark)
		default:
			c.circle(x, 9, 1.7, dark)
		}
	}
	switch e {
	case emojiHappy, emojiLove:
		curve(17, 5, 3)
	case emojiLaugh:
		c.circle(12, 15.4, 4.4, dark)
		c.rect(7, 10.8, 10, 3.4, face)
		c.circle(12, 17.6, 2, red)
	case emojiAngry:
		curve(15, 4.2, -2.4)
	case emojiCry:
		curve(15, 4, -2.4)
		c.capsule(7, 12, 7, 17, 2.6, blue)
		c.capsule(17, 12, 17, 15, 2.6, blue)
	case emojiShock:
		c.circle(12, 16.5, 2.8, dark)
	}
}

// feel taraftarın o an gösterdiği duygudur; size 0 ise göstermiyor. Keyif ne
// kadar uçtaysa (çok mutlu ya da çok kızgın) o kadar çok kişi gösterir.
func (w *crowd) feel(g *Game, mood float64, seat int) (e emoji, size float64) {
	pick := func(n int) float64 { return float64(hash(seat, n)%1000) / 1000 }
	span := 1.5 + 1.3*pick(40)
	now := float64(g.ticks)/60/span + 20*pick(41)
	turn, at := math.Modf(now)
	if pick(6000+int(turn)) > 0.07+0.33*math.Abs(mood) {
		return 0, 0
	}
	size = min(1, at*7, (1-at)*7)
	taste := pick(7000 + int(turn))
	switch {
	case mood > 0.3:
		e = []emoji{emojiHappy, emojiLaugh, emojiLove}[int(taste*3)]
	case mood < -0.3 && taste < 0.65:
		e = emojiAngry
	case mood < -0.3:
		e = []emoji{emojiCry, emojiShock}[int(taste*20)%2]
	default:
		e = emoji(int(taste * emojiCount))
	}
	return e, size
}
