package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"futbol/sim"
)

func toolGame() *Game {
	g := newGame()
	g.set.Test = 1
	g.openClubFile()
	g.startMatch()
	for g.match.Phase != sim.Playing {
		g.step([2]sim.Input{})
	}
	return g
}

func TestToolsOnlyInTestMatches(t *testing.T) {
	g := newGame()
	if g.startMatch(); g.toolButtons() != nil {
		t.Error("test modu kapalıyken araçlar görünüyor")
	}
	g = toolGame()
	if len(g.toolButtons()) != len(tools) {
		t.Fatal("test maçında araçlar yok")
	}
	g.net.live = true
	if g.toolButtons() != nil {
		t.Error("online maçta araçlar var")
	}
	g.net.live = false
	if g.paused = true; g.toolButtons() != nil {
		t.Error("duraklatılmışken araçlar var")
	}
}

func TestToolClicks(t *testing.T) {
	g := toolGame()
	click := func(i int) {
		g.clickOn(g.toolButtons()[i])
		g.useTools()
		g.mouse.click = false
	}
	click(3)
	if click(4); !g.match.Frozen[sim.Away] || !g.match.ClockStopped {
		t.Error("açılıp kapanan araçlar açılmadı")
	}
	click(0)
	if g.step([2]sim.Input{}); g.match.Score != [2]int{1, 0} {
		t.Errorf("gol sayılmadı: %v", g.match.Score)
	}
}

func TestToolTapDoesNotMoveStick(t *testing.T) {
	g := toolGame()
	g.touch.active = true
	g.view = fit(2400, 1080)
	g.touch.keep = g.toolButtons()
	b := g.touch.keep[0]
	g.touch.feed([]finger{{id: ebiten.TouchID(1), x: b.x + b.w/2, y: b.y + b.h/2}}, g.view)
	if g.touch.held {
		t.Error("araca dokunmak oyuncuyu koşturdu")
	}
	controls := g.touch.controls(g.view)
	for i, r := range controls[:touchCount] {
		for _, b := range g.touch.keep {
			if r.x+r.r > b.x && r.x-r.r < b.x+b.w && r.y+r.r > b.y && r.y-r.r < b.y+b.h {
				t.Errorf("oyun düğmesi %d aracın üstünde", i)
			}
		}
	}
}
