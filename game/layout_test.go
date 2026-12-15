package game

import (
	"math"
	"testing"
)

func (g *Game) touchAt(x, y float64, down bool) {
	var now []finger
	if down {
		now = []finger{{id: 5, x: x, y: y}}
	}
	g.touch.feed(now, g.view)
	g.mouse = mouse{finger: g.mouse.finger}
	g.mouse.follow(&g.touch)
}

func TestSettingsFromPauseReturnToMatch(t *testing.T) {
	g := newGame()
	g.startMatch()
	g.paused = true
	m := g.match
	g.clickOn(g.buttons()[panelSettings])
	if g.updateMatch(false); g.screen != settingsScreen {
		t.Fatal("duraklatmadan ayarlar açılmadı")
	}
	g.setView.tab = 1
	g.clickOn(settingsButtons(1)[setRows+3]) // oyuncu değişimi: elle
	if g.updateSettings(); !m.ManualSwitch {
		t.Error("ayar süren maça geçmedi")
	}
	g.clickOn(settingsButtons(1)[setBack])
	if g.updateSettings(); g.screen != matchScreen || !g.paused || g.match != m {
		t.Error("ayarlardan duraklatılmış maça dönülmedi")
	}
}

func TestDragMovesControlAndSaves(t *testing.T) {
	g := newGame()
	g.view = phone
	g.openLayout()
	from := g.touch.controls(phone)[touchPass]
	g.touchAt(from.x+10, from.y, true)
	g.updateLayout()
	g.touchAt(310, 600, true)
	g.updateLayout()
	g.touchAt(0, 0, false)
	g.updateLayout()
	to := g.touch.controls(phone)[touchPass]
	if math.Abs(to.x-300) > 1e-6 || math.Abs(to.y-600) > 1e-6 || g.layout.drag != -1 {
		t.Fatalf("düğme (300, 600) yerine (%v, %v)'de", to.x, to.y)
	}
	// Çubuğun tarafındaki düğmeye basmak oyuncuyu koşturmamalı.
	g.touchAt(300, 600, true)
	g.touchAt(340, 600, true)
	if in := g.touch.read(); in.Move.Len() != 0 || g.touch.held {
		t.Errorf("düğme parmağı çubuğu oynattı: %+v", in)
	}
	g.touchAt(0, 0, false)
	g.touchAt(300, 300, true)
	if !g.touch.held {
		t.Error("boş yere dokununca çubuk açılmadı")
	}
	g.touchAt(0, 0, false)

	// Ekran dışına sürüklenen kontrol kenarda kalmalı.
	g.moveControl(touchStick, -5000, 5000)
	s, b := phone.visible(), g.touch.controls(phone)[touchStick]
	if b.x-b.r < s.x-1e-6 || b.y+b.r > s.y+s.h+1e-6 {
		t.Errorf("çubuk ekrandan çıktı: %+v", b)
	}
	g.clickOn(layoutButtons()[layoutReset])
	if g.updateLayout(); g.set != defaults {
		t.Errorf("sıfırlanmadı: %+v", g.set)
	}
	g.clickOn(layoutButtons()[layoutDone])
	if g.updateLayout(); g.screen != settingsScreen {
		t.Error("Bitti ayarlara dönmedi")
	}
}

func TestSideFlipMirrorsCustomLayout(t *testing.T) {
	g := newGame()
	g.view = phone
	g.moveControl(touchShoot, 900, 300)
	g.openSettings()
	g.setView.tab = touchTab
	g.clickOn(settingsButtons(touchTab)[setRows+5])
	g.updateSettings()
	if b := g.touch.controls(phone)[touchShoot]; math.Abs(b.x-(designW-900)) > 1e-6 || b.y != 300 {
		t.Errorf("özel yer aynalanmadı: %+v", b)
	}
}

func TestHoldingPlusRepeats(t *testing.T) {
	g := newGame()
	g.openSettings()
	g.setView.tab = touchTab
	plus := settingsButtons(touchTab)[setRows+1]
	g.clickOn(plus)
	g.mouse.down = true
	g.updateSettings()
	if g.set.Scale != defaults.Scale+1 {
		t.Fatalf("tek basış: %d", g.set.Scale)
	}
	g.mouse.click = false
	for range repeatDelay + 2*repeatEvery {
		g.updateSettings()
	}
	if g.set.Scale != defaults.Scale+4 {
		t.Errorf("basılı tutunca: %d", g.set.Scale)
	}
	g.mouse.down = false
	for range 60 {
		g.updateSettings()
	}
	if g.set.Scale != defaults.Scale+4 {
		t.Error("bırakınca durmadı")
	}
}
