package game

import (
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

var previewSigns = [touchCount]sign{signShoot, signPass, signSprint, signPause, signTrick}

// layoutView düğme yerleştirme ekranının durumudur.
type layoutView struct {
	drag   int     // sürüklenen kontrol, yoksa -1
	dx, dy float64 // parmağın kontrolün merkezine uzaklığı
	repeat repeater
}

func (g *Game) openLayout() { g.screen, g.layout = layoutScreen, layoutView{drag: -1} }

const (
	layoutMinus = iota
	layoutPlus
	layoutDone
	layoutReset
)

func layoutButtons() []button {
	return []button{
		layoutMinus: {designW/2 - 170, 300, 60, 60, iconMinus, ""},
		layoutPlus:  {designW/2 + 110, 300, 60, 60, iconPlus, ""},
		layoutDone:  {designW/2 - 170, 380, 160, 56, iconDone, "Bitti"},
		layoutReset: {designW/2 + 10, 380, 160, 56, iconAgain, "Sıfırla"},
	}
}

func (g *Game) updateLayout() {
	e := &g.layout
	if e.drag >= 0 {
		if g.mouse.down && !g.mouse.click {
			g.moveControl(e.drag, g.mouse.x-e.dx, g.mouse.y-e.dy)
			return
		}
		e.drag = -1
		g.settingsChanged() // bırakınca kaydet
	}
	// Kontroller ortadaki düğmelerden önce gelir: üstlerine bırakılan bir
	// kontrol hep geri çekilebilsin.
	list := g.touch.controls(g.view)
	if g.mouse.click {
		if i := pickControl(list, g.mouse.x, g.mouse.y); i >= 0 {
			e.drag, e.dx, e.dy = i, g.mouse.x-list[i].x, g.mouse.y-list[i].y
			return
		}
	}
	hit, again := e.repeat.hit(g.mouse, layoutButtons())
	size := settingsTabs[touchTab].rows[0]
	switch {
	case hit == layoutMinus || hit == layoutPlus:
		if size.change(&g.set, hit*2-1) {
			g.settingsChanged()
		}
	case again:
	case hit == layoutReset:
		g.set.Spots = spots{}
		g.settingsChanged()
	case hit == layoutDone || g.escape || pressed(ebiten.KeyEnter) || g.pads.pressed(padBack, padPass, padShoot):
		g.screen = settingsScreen
	}
}

// moveControl kontrolü tasarım koordinatındaki yere taşır; ekrandan çıkmaz.
func (g *Game) moveControl(i int, x, y float64) {
	s, r := g.view.visible(), g.touch.controls(g.view)[i].r
	x = min(s.x+s.w-r, max(s.x+r, x))
	y = min(s.y+s.h-r, max(s.y+r, y))
	g.set.Spots[i] = spot{(x - s.x) / s.w, (y - s.y) / s.h}
	g.touch.spots = g.set.Spots
}

// pickControl noktanın altındaki, merkezi en yakın kontrolü bulur, yoksa -1.
func pickControl(list [controlCount]round, x, y float64) int {
	best, near := -1, 1.0
	for i, b := range list {
		if b.r == 0 {
			continue
		}
		if d := math.Hypot(x-b.x, y-b.y) / b.r; d <= near {
			best, near = i, d
		}
	}
	return best
}

// crowded birbirine değen iki kontrol olduğunu bildirir.
func crowded(list [controlCount]round) bool {
	for i, b := range list {
		for _, o := range list[:i] {
			if math.Hypot(b.x-o.x, b.y-o.y) < b.r+o.r {
				return true
			}
		}
	}
	return false
}

func (g *Game) drawLayout(c canvas) {
	const cx = designW / 2
	g.drawScore(c)
	c.rect(cx-200, 190, 400, 270, panelBack)
	c.rect(cx-200, 190, 400, 5, gold)
	c.text("Düğmeleri sürükle", cx, 226, 26, text.AlignCenter, white)
	list := g.touch.controls(g.view)
	note, clr := "Çubuğu ve düğmeleri istediğin yere taşı", muted
	if crowded(list) {
		note, clr = "Bazı düğmeler üst üste", gold
	}
	c.text(note, cx, 264, 15, text.AlignCenter, clr)
	buttons := layoutButtons()
	over := g.mouse.over(buttons)
	for i, b := range buttons {
		size := 20.0
		if i <= layoutPlus {
			size = 32
		}
		b.draw(c, size, i == over && g.layout.drag < 0)
	}
	c.text("%"+strconv.Itoa(scaleMin+scaleStep*g.set.Scale), cx, 330, 28, text.AlignCenter, gold)
	g.drawControls(c, previewSigns)
	if d := g.layout.drag; d >= 0 {
		c.ring(list[d].x, list[d].y, list[d].r+5, 5, gold)
	}
}
