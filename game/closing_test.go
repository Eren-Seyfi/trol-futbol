package game

import (
	"testing"

	"futbol/sim"
)

func TestClosingAsksOnlyDuringAMatch(t *testing.T) {
	g := newGame()
	if stop, err := g.updateClosing(false); stop || err != nil {
		t.Error("kapatılmadan soru soruldu")
	}
	if _, err := g.updateClosing(true); err != ErrQuit {
		t.Error("menüde kapatmak hemen çıkmadı")
	}
	g.openLeague()
	g.league = true
	g.startMatch()
	if _, err := g.updateClosing(true); err != nil || !g.closing.open || !g.paused {
		t.Fatal("süren maçta sorulmadan kapandı")
	}
	if _, err := g.updateClosing(true); err != nil {
		t.Error("çarpıya çift tıklamak onay sayıldı")
	}
	g.clickOn(g.buttons()[closeStay])
	if _, err := g.updateClosing(false); err != nil || g.closing.open || g.paused || g.club.League.Week() != 0 {
		t.Error("vazgeçince maça dönülmedi")
	}
	g.mouse = mouse{}
	g.paused = true // duraklatılmış maça duraklatılmış dönülür
	g.updateClosing(true)
	g.clickOn(g.buttons()[closeStay])
	if g.updateClosing(false); !g.paused {
		t.Error("duraklatılmış maç kendiliğinden başladı")
	}
	g.updateClosing(true)
	g.clickOn(g.buttons()[closeQuit])
	if _, err := g.updateClosing(false); err != ErrQuit || g.club.League.Week() != 1 || g.club.Lost != 1 {
		t.Error("onaylayınca yenilgi yazılıp çıkılmadı")
	}
}

func TestSecondCloseConfirms(t *testing.T) {
	g := newGame()
	g.startMatch()
	g.updateClosing(true)
	for range closeGuard {
		g.updateClosing(false)
	}
	if _, err := g.updateClosing(true); err != ErrQuit {
		t.Error("onay açıkken yeniden kapatmak çıkmadı")
	}
	g = newGame()
	g.startMatch()
	g.match.Phase = sim.FullTime
	if _, err := g.updateClosing(true); err != ErrQuit {
		t.Error("biten maçta soru soruldu")
	}
	checkButtons(t, "kapatma", closingButtons(ui{k: 1.3}))
	checkButtons(t, "büyük kapatma", closingButtons(ui{true, 1.3}))
}
