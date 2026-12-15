package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// navigate düğmelerle dolu bir ekranı fare, parmak, klavye ve kolla gezdirir.
// at odaktaki düğmedir; yeni odağı ve basılan düğmeyi (yoksa -1) verir.
func (g *Game) navigate(list []button, at int) (focus, hit int) {
	focus = min(max(at, 0), len(list)-1)
	if i := g.mouse.over(list); i >= 0 && (g.mouse.moved || g.mouse.click) {
		focus = i
	}
	if i := g.mouse.clicked(list); i >= 0 {
		return i, i
	}
	dx, dy := g.pads.side, g.pads.move
	switch {
	case pressed(ebiten.KeyArrowLeft):
		dx = -1
	case pressed(ebiten.KeyArrowRight):
		dx = 1
	case pressed(ebiten.KeyArrowUp):
		dy = -1
	case pressed(ebiten.KeyArrowDown):
		dy = 1
	case pressed(ebiten.KeyEnter) || g.pads.pressed(padPass):
		return focus, focus
	}
	if dx != 0 || dy != 0 {
		if next := neighbour(list, focus, dx, dy); next != focus {
			g.sound.blipMove()
			focus = next
		}
	}
	return focus, -1
}

// neighbour verilen yöndeki en yakın düğmedir; yoksa yerinde kalır.
func neighbour(list []button, from, dx, dy int) int {
	mid := func(b button) (float64, float64) { return b.x + b.w/2, b.y + b.h/2 }
	x, y := mid(list[from])
	best, bestCost := from, math.Inf(1)
	for i, b := range list {
		if b.w == 0 { // o an ekranda olmayan düğme
			continue
		}
		bx, by := mid(b)
		along := (bx-x)*float64(dx) + (by-y)*float64(dy)
		across := math.Abs((bx-x)*float64(dy)) + math.Abs((by-y)*float64(dx))
		if cost := along + 2.5*across; along > 1 && cost < bestCost {
			best, bestCost = i, cost
		}
	}
	return best
}

// leaving geri dönme isteğidir: Esc, Android geri hareketi ya da kolda B.
func (g *Game) leaving() bool { return g.escape || g.pads.pressed(padBack, padShoot) }

// drawTab seçili olabilen düğmeyi çizer; odak, seçimle karışmasın diye
// çerçeveyle gösterilir.
func (g *Game) drawTab(c canvas, b button, size float64, on, focused bool) {
	b.draw(c, size, on)
	if focused && !g.touch.active {
		c.frame(b.x+1.5, b.y+1.5, b.w-3, b.h-3, 3, white)
	}
}

// lit düğmenin vurgulanacağını söyler. Dokunmatikte odak gösterilmez.
func (g *Game) lit(i, focus int) bool { return i == focus && !g.touch.active }
