package game

import (
	"os"
	"path/filepath"
	"testing"

	"futbol/sim"
	"futbol/team"
)

func TestSettingsTableIsComplete(t *testing.T) {
	for name, n := range map[string][2]int{
		"hız":  {len(settingsTabs[1].rows[0].values), len(speedPercent)},
		"alfa": {len(settingsTabs[2].rows[1].values), len(touchAlphas)},
	} {
		if n[0] != n[1] {
			t.Errorf("%s: %d yazı, %d değer", name, n[0], n[1])
		}
	}
	seen := map[*int]bool{}
	s := defaults
	for _, tab := range settingsTabs {
		if len(tab.rows) == 0 || len(tab.rows) > settingsCount {
			t.Errorf("%s: %d satır", tab.name, len(tab.rows))
		}
		for _, r := range tab.rows {
			if p := r.at(&s); seen[p] {
				t.Errorf("%s başka bir ayarla aynı alanı değiştiriyor", r.name)
			} else {
				seen[p] = true
			}
		}
	}
}

func TestSettingsSurviveRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "yeni", "ayarlar.json")
	if loadSettings(path) != defaults {
		t.Error("dosya yokken varsayılanlar gelmeli")
	}
	want := defaults
	want.Crowd, want.Side, want.Spots[touchPass] = 3, 1, spot{0.25, 0.5}
	if err := saveJSON(path, want); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(path); got != want {
		t.Errorf("kaydedilen %+v, okunan %+v", want, got)
	}
	for _, bad := range []string{"", "{", `{"Crowd": 99, "Speed": -1, "Master": 10}`, `{"Crowd": "x"}`, `{"Rules": {}, "Saved": [{}]}`} {
		if err := os.WriteFile(path, []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := loadSettings(path); got != defaults {
			t.Errorf("bozuk dosya %q: %+v", bad, got)
		}
	}
}

func TestSettingsClicks(t *testing.T) {
	g := newGame()
	g.file = filepath.Join(t.TempDir(), "a.json")
	g.openSettings()
	click := func(i int) {
		g.clickOn(settingsButtons(g.setView.tab)[i])
		g.updateSettings()
	}
	click(1)           // Oynanış
	click(setRows + 1) // oyun hızı +
	if g.set.Speed != 2 || loadSettings(g.file).Speed != 2 {
		t.Errorf("oyun hızı değişmedi ya da kaydedilmedi: %+v", g.set)
	}
	click(touchTab)
	click(setRows + 5) // çubuk sağda
	if !g.touch.mirror {
		t.Error("çubuk tarafı hemen uygulanmadı")
	}
	click(setReset)
	if g.set != defaults || g.touch.mirror {
		t.Errorf("sıfırlama: %+v", g.set)
	}
	click(setBack)
	if g.screen != menuScreen {
		t.Error("geri düğmesi menüye dönmedi")
	}
}

func TestGameplaySettingsReachMatch(t *testing.T) {
	g := newGame()
	g.set.Rules, g.set.Switch = sim.Rules{Players: 4, Halves: 3, Seconds: 180}, 1
	g.startMatch()
	if g.match.HalfLength != 180 || g.match.Rules != g.set.Rules || !g.match.ManualSwitch {
		t.Errorf("maça geçmedi: %v %v", g.match.HalfLength, g.match.ManualSwitch)
	}
	for speed, want := range map[int]float64{0: 8, 1: 10, 2: 12.5} {
		g.set.Speed = speed
		g.startMatch()
		g.match.Phase, g.match.Clock = sim.Playing, 0
		for range 600 {
			g.match.Ball, g.match.Owner = sim.Ball{Pos: sim.Vec{X: sim.FieldW / 2, Y: sim.FieldH / 2}}, -1 // gol olmasın
			g.play([2]sim.Input{})
		}
		if d := g.match.Clock - want; d < -0.1 || d > 0.1 {
			t.Errorf("hız %d: 10 saniyede saat %v ilerledi", speed, g.match.Clock)
		}
	}
}

// Yavaş oyunda atlanan karede basılan pas bir sonraki adıma kalmalı.
func TestSlowGameKeepsPass(t *testing.T) {
	g := newGame()
	g.set.Speed = 0
	g.startMatch()
	g.play([2]sim.Input{{Pass: true}}) // birikim 80: adım yok
	if !g.passed[0] {
		t.Fatal("pas unutuldu")
	}
	if g.play([2]sim.Input{}); g.passed[0] {
		t.Error("pas işlenmedi")
	}
}

func TestTestModeKeepsRealClub(t *testing.T) {
	g := newGame()
	g.file = filepath.Join(t.TempDir(), "ayarlar.json")
	g.club.Name, g.club.Coins = "ÇINAR SK", 777
	g.clubChanged()
	toggle := func(k int) {
		g.setView.tab = testTab
		g.clickOn(settingsButtons(testTab)[setRows+k])
		g.updateSettings()
	}

	g.openSettings()
	toggle(1)
	if !g.club.Test || len(g.club.Owned) != len(team.Pool) {
		t.Fatal("test modu açılmadı")
	}
	g.club.Name = "DENEME"
	g.clubChanged()
	g.clickOn(settingsButtons(testTab)[setReset])
	if g.updateSettings(); g.set.Test != 1 {
		t.Error("varsayılana dönmek test modunu kapattı")
	}

	g.startMatch()
	for range 300 {
		g.step([2]sim.Input{{Move: sim.Vec{X: 1}, Sprint: true}})
	}
	for _, p := range g.match.Players {
		if p.Team == sim.Home && p.Stamina != 1 {
			t.Errorf("%d numara yoruldu: %v", p.Slot+1, p.Stamina)
		}
	}
	g.openSettings() // maçın ortasında değişmez
	if toggle(0); !g.club.Test {
		t.Error("maçtayken takım değişti")
	}

	g.openMenu()
	g.openSettings()
	toggle(0)
	if g.club.Test || g.club.Name != "ÇINAR SK" || g.club.Coins != 777 {
		t.Errorf("gerçek takım geri gelmedi: %s %d", g.club.Name, g.club.Coins)
	}
	toggle(1)
	if g.club.Name != "DENEME" {
		t.Errorf("test takımı saklanmadı: %s", g.club.Name)
	}
}
