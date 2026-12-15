package game

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
)

// closing süren maçta pencere kapatılırken sorulan onayın durumudur.
type closing struct {
	open   bool
	paused bool // sorulmadan önce maç zaten duruyordu
	focus  int
	age    int
}

// Onayın düğmeleri.
const (
	closeStay = iota
	closeQuit
)

// closeGuard çarpıya çift tıklamanın onay sayılmasını önler (kare).
const closeGuard = 45

func closingButtons(u ui) []button {
	list := []button{
		closeStay: {icon: iconPlay, label: "Maça dön"},
		closeQuit: {icon: iconLeave, label: "Oyunu kapat"},
	}
	row([]*button{&list[0], &list[1]}, u.size(240, 290), 418, u.size(44, 84))
	return list
}

// running bir insanın oynadığı, bitmemiş bir maç olduğunu söyler; maçın
// üstünde ayarlar açık olabilir.
func (g *Game) running() bool { return g.humans > 0 && g.match.Phase != sim.FullTime }

// updateClosing pencerenin kapatılmasıyla ilgilenir; asked bu karede çarpıya
// basıldığıdır. stop dönerse karede başka iş yapılmaz. Maç yoksa oyun hemen
// kapanır, varsa önce sorulur; onay açıkken çarpıya yeniden basmak da onaylar.
func (g *Game) updateClosing(asked bool) (stop bool, err error) {
	v := &g.closing
	if !v.open {
		if !asked {
			return false, nil
		}
		if !g.running() {
			return true, ErrQuit
		}
		*v = closing{open: true, paused: g.paused}
		g.paused = true
		g.sound.pauseChant(true)
		return true, nil
	}
	if !g.running() { // online maç biz düşünürken bitti ya da koptu
		v.open = false
		return asked, quitIf(asked)
	}
	if g.net.live && g.net.client != nil { // maç karşıda sürüyor: boş girdi yolla
		g.net.client.Input(sim.Input{})
	}
	v.age++
	hit := -1
	v.focus, hit = g.navigate(closingButtons(g.ui()), v.focus)
	switch {
	case hit == closeQuit || asked && v.age > closeGuard:
		g.abandon()
		return true, ErrQuit
	case hit == closeStay || g.leaving():
		v.open = false
		g.waitShoot = [2]bool{true, true}
		if g.paused = v.paused; !g.paused {
			g.sound.pauseChant(false)
		}
	}
	return true, nil
}

func quitIf(quit bool) error {
	if quit {
		return ErrQuit
	}
	return nil
}

func (g *Game) drawClosing(c canvas) {
	list := closingButtons(g.ui())
	m := g.match
	panel(c, "OYUN KAPATILSIN MI?", itoa(m.Score[0])+" - "+itoa(m.Score[1]), "", list)
	note := "Bu maç yarıda kalır, sonucu kaydedilmez"
	switch {
	case g.league:
		note = "Lig maçı sürüyor: kapatırsan 3-0 hükmen yenilirsin"
	case g.net.live:
		note = "Online maç sürüyor: kapatırsan odadan çıkarsın"
	}
	c.text(note, designW/2, 400, 18, text.AlignCenter, colorBad)
	for i, b := range list {
		b.draw(c, g.ui().size(18, 26), g.lit(i, g.closing.focus))
	}
}
