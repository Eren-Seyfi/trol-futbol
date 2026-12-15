package game

import (
	"testing"

	"futbol/sim"
)

// clickOn fareyi düğmenin ortasına götürüp tıklanmış gibi yapar.
func (g *Game) clickOn(b button) {
	g.mouse = mouse{x: b.x + b.w/2, y: b.y + b.h/2, moved: true, click: true}
}

func TestMenuClickOpensEveryRow(t *testing.T) {
	for i, b := range menuButtons(ui{k: 1}) {
		g := newGame()
		g.clickOn(b)
		g.updateMenu()
		want := setupScreen
		switch i {
		case choiceLeague:
			want = leagueScreen
		case choiceOnline:
			want = onlineScreen
		case choiceClub:
			want = clubScreen
		case choiceSoundTest:
			want = soundScreen
		case choiceSettings:
			want = settingsScreen
		}
		if g.screen != want || g.choice != i {
			t.Errorf("%s: ekran %d, seçim %d", b.label, g.screen, g.choice)
		}
	}
}

// Fare yalnızca oynayınca seçer; durduğu yer klavyeyle seçimi ezmemeli.
func TestRestingMouseDoesNotStealSelection(t *testing.T) {
	g := newGame()
	g.clickOn(menuButtons(ui{k: 1})[0])
	g.mouse.moved, g.mouse.click = false, false
	before := g.choice
	if g.updateMenu(); g.choice != before || g.screen != menuScreen {
		t.Errorf("duran fare seçimi değiştirdi: %d", g.choice)
	}
	g.mouse.moved = true
	if g.updateMenu(); g.choice != 0 || g.screen != menuScreen {
		t.Errorf("üstüne gelinen satır seçilmedi: %d", g.choice)
	}
}

func TestPauseButtons(t *testing.T) {
	g := newGame()
	g.startMatch()
	g.paused = true
	g.clickOn(g.buttons()[panelMain])
	if g.updateMatch(false); g.paused || g.screen != matchScreen {
		t.Error("Devam düğmesi maçı sürdürmedi")
	}
	g.paused = true
	g.clickOn(g.buttons()[panelMenu])
	if g.updateMatch(false); g.screen != menuScreen {
		t.Error("Ana menü düğmesi menüye dönmedi")
	}
}

func TestResultButtonsWaitForDelay(t *testing.T) {
	g := newGame()
	g.startMatch()
	old := g.match
	g.match.Phase = sim.FullTime
	again := panelButtons(sign{}, ui{k: 1})[panelMain]
	for range resultDelay - 1 {
		g.clickOn(again)
		g.updateMatch(false)
	}
	if g.match != old {
		t.Fatal("düğme bekleme süresi dolmadan çalıştı")
	}
	if g.updateMatch(false); g.match == old || g.screen != matchScreen {
		t.Error("Tekrar oyna düğmesi yeni maç başlatmadı")
	}
}

func TestSoundTestButtons(t *testing.T) {
	g := newGame()
	g.openSoundTest()
	for i, b := range soundRows() {
		g.clickOn(b)
		if g.updateSoundTest(); g.test.selected != i {
			t.Errorf("%s tıklanınca %d. satır seçildi", b.label, g.test.selected)
		}
	}
	g.clickOn(soundButtons(false, ui{k: 1})[soundAll])
	if g.updateSoundTest(); !g.test.sequence {
		t.Error("Hepsini çal düğmesi sırayı başlatmadı")
	}
	g.clickOn(soundButtons(true, ui{k: 1})[soundBack])
	if g.updateSoundTest(); g.screen != menuScreen {
		t.Error("Geri düğmesi menüye dönmedi")
	}
}

func TestButtonsFitAndDoNotOverlap(t *testing.T) {
	for name, list := range map[string][]button{
		"menü": menuButtons(ui{k: 1}), "panel": panelButtons(sign{}, ui{k: 1}), "ses": append(soundRows(), soundButtons(false, ui{k: 1})...),
		"ayarlar": settingsButtons(touchTab), "duraklatma": pauseButtons(ui{k: 1}), "yerleşim": layoutButtons(), "büyük menü": menuButtons(ui{true, 1}), "büyük panel": panelButtons(sign{}, ui{true, 1}),
		"büyük ses": append(soundRows(), soundButtons(false, ui{true, 1})...),
	} {
		checkButtons(t, name, list)
	}
	for i := range menuScales { // en küçük ve en büyük ayar da sığmalı
		k := float64(menuScaleMin+menuScaleStep*i) / 100
		for _, big := range []bool{false, true} {
			u := ui{big, k}
			name := menuScales[i] + map[bool]string{false: " fare ", true: " parmak "}[big]
			checkButtons(t, name+"menü", menuButtons(u))
			checkButtons(t, name+"panel", panelButtons(sign{}, u))
			checkButtons(t, name+"duraklatma", pauseButtons(u))
			checkButtons(t, name+"ses", append(soundRows(), soundButtons(false, u)...))
			checkButtons(t, name+"takım", hubButtons(u))
			checkButtons(t, name+"oda", roomButtons(u))
		}
	}
	if got := (mouse{x: 5, y: 5}).over(menuButtons(ui{k: 1})); got != -1 {
		t.Errorf("boşluk %d. düğmeyi seçti", got)
	}
}

func checkButtons(t *testing.T, name string, list []button) {
	t.Helper()
	for i, b := range list {
		if b.x < 0 || b.y < 0 || b.x+b.w > designW || b.y+b.h > designH {
			t.Errorf("%s %d. düğme ekrana sığmıyor", name, i)
		}
		for _, o := range list[:i] {
			if b.x < o.x+o.w && o.x < b.x+b.w && b.y < o.y+o.h && o.y < b.y+b.h {
				t.Errorf("%s: %q ile %q üst üste", name, b.label, o.label)
			}
		}
	}
}
