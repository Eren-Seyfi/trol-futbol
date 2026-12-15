package game

import (
	"path/filepath"
	"testing"

	"futbol/sim"
)

func (g *Game) clickItem(i int) {
	g.clickOn(itemButtons()[i])
	g.updateItems()
}

func TestEveryItemIsDrawnAndNamed(t *testing.T) {
	names := map[string]bool{}
	for k := sim.Tomato; k < sim.ItemKinds; k++ {
		l := itemLooks[k]
		if l.name == "" || l.draw == nil || names[l.name] {
			t.Errorf("%d numaralı eşyanın adı ya da çizimi eksik: %q", k, l.name)
		}
		if names[l.name] = true; sim.ItemStats[k].Splat != (l.wet.A > 0) {
			t.Errorf("%s: lekesiyle özelliği uyuşmuyor", l.name)
		}
	}
	checkButtons(t, "eşyalar", itemButtons())
}

func TestItemsAreChosen(t *testing.T) {
	g := newGame()
	g.file = filepath.Join(t.TempDir(), "ayarlar.json")
	g.accept()
	if g.setupButtons()[setupItems].w != 0 {
		t.Error("eşya düğmesi sakin maçta duruyor")
	}
	g.clickSetup(setupCrazy)
	g.clickSetup(setupItems)
	if g.screen != itemsScreen {
		t.Fatal("eşya ekranı açılmadı")
	}
	total := len(picks)
	count := func(want int, what string) {
		t.Helper()
		if n := g.set.Rules.PickCount(); n != want {
			t.Errorf("%s: %d seçenek açık, %d olmalı", what, n, want)
		}
	}
	count(total, "ilk açılış")
	g.clickItem(itemsList)
	count(total-1, "birini kapatınca")
	if g.set.Rules.Allows(picks[0]) {
		t.Error("basılan eşya kapanmadı")
	}
	g.clickItem(itemsNone)
	count(0, "hiçbiri")
	g.clickItem(itemsMix)
	count(mixSize, "rastgele")
	g.clickItem(itemsNone)
	g.clickItem(itemsList + 3)
	g.clickItem(itemsDone)
	if g.screen != setupScreen {
		t.Fatal("ayarlara dönülmedi")
	}
	want := g.set.Rules.Banned
	g.clickSetup(setupSave)
	g.clickSetup(setupCrazy) // kapat: ayar yeniden varsayılana eşit
	if g.set.Rules != sim.DefaultRules {
		t.Errorf("mod kapanınca iz kaldı: %+v", g.set.Rules)
	}
	if again := loadSettings(g.file); again.Banned != want || again.Saved[0].Banned != want {
		t.Error("seçim dosyaya yazılmadı")
	}
	g.clickSetup(setupCrazy)
	count(1, "yeniden açınca")
	g.clickSetup(setupStart)
	if g.match.Rules.PickCount() != 1 {
		t.Error("seçim maça geçmedi")
	}
}

func TestEveryPickIsExplained(t *testing.T) {
	names := map[string]bool{}
	for _, k := range picks {
		name := pickName(k)
		lines := wrap(abouts[k], 16, previewW-2*previewPad-4)
		if name == "" || names[name] || abouts[k] == "" || pickNote(k) == "" {
			t.Errorf("%d numaralı seçeneğin adı ya da açıklaması eksik: %q", k, name)
		}
		limit := 3 // altındaki sayılara yer kalsın
		if _, event := eventLooks[k]; event {
			limit = 3
		}
		if names[name] = true; len(lines) > limit {
			t.Errorf("%s: açıklama %d satır, sığmıyor", name, len(lines))
		}
	}
	if len(abouts) != len(picks) {
		t.Errorf("%d açıklama, %d seçenek var", len(abouts), len(picks))
	}
}

func TestPreviewOpensOnHoverBesideTheButton(t *testing.T) {
	g := newGame()
	g.setCrazy(true)
	g.openItems()
	for i, b := range itemButtons()[itemsList:] {
		g.mouse = mouse{x: b.x + b.w/2, y: b.y + b.h/2, moved: true}
		g.updateItems()
		g.mouse.moved = false
		for range hoverWait + 1 {
			g.updateItems()
		}
		v := &g.itemsView
		if v.show.kind != picks[i] {
			t.Fatalf("%s: pencere açılmadı", pickName(picks[i]))
		}
		checkButtons(t, pickName(picks[i]), []button{b, v.show.place(b)})
	}
	if g.set.Rules.Banned != 0 {
		t.Error("üstüne gelmek seçimi değiştirdi")
	}
	g.mouse = mouse{x: 5, y: 5, moved: true}
	if g.updateItems(); g.itemsView.show.kind != sim.NoItem {
		t.Error("fare çekilince pencere kapanmadı")
	}
}

func TestPreviewOpensOnLongPress(t *testing.T) {
	g := newGame()
	g.setCrazy(true)
	g.openItems()
	g.touch.active = true
	b := itemButtons()[itemsList+5]
	press := mouse{x: b.x + 5, y: b.y + 5, moved: true, down: true}
	g.mouse = press
	g.mouse.click = true
	g.updateItems()
	if g.set.Rules.Allows(picks[5]) {
		t.Error("dokunuş seçimi değiştirmedi")
	}
	g.mouse = press
	for range holdWait {
		g.updateItems()
	}
	if g.itemsView.show.kind != picks[5] || !g.set.Rules.Allows(picks[5]) {
		t.Error("basılı tutunca pencere açılmadı ya da seçim geri gelmedi")
	}
	g.mouse = mouse{}
	if g.updateItems(); g.itemsView.show.kind == sim.NoItem {
		t.Error("parmak kalkınca pencere kapandı")
	}
	g.mouse = press
	g.mouse.click = true
	if g.updateItems(); g.itemsView.show.kind != sim.NoItem || !g.set.Rules.Allows(picks[5]) {
		t.Error("dokunuş pencereyi kapatmadı ya da altındakine de bastı")
	}
}
