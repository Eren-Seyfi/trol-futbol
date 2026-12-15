package game

import (
	"github.com/hajimehoshi/ebiten/v2"

	"futbol/sim"
)

// tool test modunda maç sırasında kullanılan bir araçtır.
type tool struct {
	sign
	key ebiten.Key
	// use aracı çalıştırır; o an kullanılamıyorsa false döner.
	use func(*sim.Match) bool
	on  func(*sim.Match) bool // açılıp kapanan araçlarda açık mı
}

var tools = []tool{
	{sign{iconShoot, "Gol at"}, ebiten.KeyDigit1, func(m *sim.Match) bool { return m.ForceGoal(sim.Home) }, nil},
	{sign{iconSteal, "Gol ye"}, ebiten.KeyDigit2, func(m *sim.Match) bool { return m.ForceGoal(sim.Away) }, nil},
	{sign{iconBoots, "Topu al"}, ebiten.KeyDigit3, func(m *sim.Match) bool { return m.GiveBall(sim.Home) }, nil},
	{sign{iconHand, "Rakip dur"}, ebiten.KeyDigit4, func(m *sim.Match) bool { m.Frozen[sim.Away] = !m.Frozen[sim.Away]; return true },
		func(m *sim.Match) bool { return m.Frozen[sim.Away] }},
	{sign{iconLock, "Saat dur"}, ebiten.KeyDigit5, func(m *sim.Match) bool { m.ClockStopped = !m.ClockStopped; return true },
		func(m *sim.Match) bool { return m.ClockStopped }},
	{sign{iconTimer, "Devre bitir"}, ebiten.KeyDigit6, (*sim.Match).EndHalf, nil},
}

// toolButtons araçların düğmeleridir; araçlar kullanılamıyorsa boştur.
func (g *Game) toolButtons() []button {
	if !g.club.Test || g.screen != matchScreen || g.net.live || g.paused || g.match.Phase == sim.FullTime {
		return nil
	}
	w, h, y := 104.0, 26.0, 671.0
	if g.touch.active {
		h = 48
	}
	list := make([]button, len(tools))
	for i, t := range tools {
		x := designW/2 + (float64(i)-float64(len(tools))/2)*w
		list[i] = button{x + 2, y, w - 4, h, t.icon, t.label}
	}
	return list
}

// useTools basılan aracı çalıştırır.
func (g *Game) useTools() {
	list := g.toolButtons()
	if list == nil {
		return
	}
	hit := g.mouse.clicked(list)
	if f := g.touch.tap; f != nil && hitButton(g.touch.controls(g.view), f.x, f.y) >= 0 {
		hit = -1 // oyun düğmesi büyütülüp aracın üstüne taşınmış olabilir
	}
	for i, t := range tools {
		if i != hit && !pressed(t.key) {
			continue
		}
		if t.use(g.match) {
			g.sound.blipAccept()
		} else {
			g.sound.blipMove()
		}
	}
}

func (g *Game) drawTools(c canvas) {
	list := g.toolButtons()
	over := g.mouse.over(list)
	for i, b := range list {
		on := tools[i].on != nil && tools[i].on(g.match)
		if !g.touch.active {
			b.label = itoa(i+1) + " " + b.label
		}
		b.draw(c, 15, on || i == over && !g.touch.active)
	}
}
