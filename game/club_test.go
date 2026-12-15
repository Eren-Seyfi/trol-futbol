package game

import (
	"os"
	"path/filepath"
	"testing"

	"futbol/sim"
	"futbol/team"
)

func TestClubScreensFit(t *testing.T) {
	g := newGame()
	g.club.Coins = 1e6
	for _, p := range team.Pool {
		g.club.Buy(p.ID)
	}
	lists := map[string][]button{"takım": hubButtons(ui{k: 1}), "isim": nameButtons(), "tribün": fansButtons()}
	for tab, name := range []string{"logo", "bayrak", "forma"} {
		g.paint.tab = paintTab(tab)
		lists["çizim "+name] = g.paintButtons()
	}
	for r, name := range team.RoleNames {
		g.clubView.shop.role = team.Role(r)
		lists["transfer "+name] = g.shopButtons()
	}
	for s := range sim.ShapeCount {
		g.club.Squads[0].Shape = sim.Shape(s)
		lists["kadro "+shapeNames[s]] = g.squadButtons()
	}
	for name, list := range lists {
		checkButtons(t, name, list)
	}
}

func TestArrowsReachEveryButton(t *testing.T) {
	g := newGame()
	for name, list := range map[string][]button{
		"takım": hubButtons(ui{k: 1}), "isim": nameButtons(), "tribün": fansButtons(), "çizim": g.paintButtons(),
		"transfer": g.shopButtons(), "kadro": g.squadButtons(),
	} {
		seen, todo := map[int]bool{0: true}, []int{0}
		for len(todo) > 0 {
			at := todo[0]
			todo = todo[1:]
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if n := neighbour(list, at, d[0], d[1]); !seen[n] {
					seen[n] = true
					todo = append(todo, n)
				}
			}
		}
		if len(seen) != len(list) {
			t.Errorf("%s: %d düğmeden %d tanesine ulaşılıyor", name, len(list), len(seen))
		}
	}
}

func TestDrawingWithTheMouse(t *testing.T) {
	g := newGame()
	g.openPaint()
	g.paint.color = 4
	before := g.club.Logo.Clone()
	ex, ey, size := g.paint.tab.easel()
	at := func(cx, cy int, click, down bool) {
		g.mouse = mouse{x: ex + (float64(cx)+0.5)*size, y: ey + (float64(cy)+0.5)*size, click: click, down: down, moved: true}
		g.updatePaint()
	}
	at(2, 2, true, true)
	at(12, 2, false, true)
	at(12, 2, false, false)
	for x := 2; x <= 12; x++ {
		if g.club.Logo.At(x, 2) != 4 {
			t.Fatalf("%d. kare boyanmadı", x)
		}
	}
	g.useTool(toolUndo)
	if !g.club.Logo.Equal(before) {
		t.Error("geri al eski çizimi getirmedi")
	}
}

func TestClubIsSavedAndLoaded(t *testing.T) {
	g := newGame()
	g.file = filepath.Join(t.TempDir(), "ayarlar.json")
	g.club.Name, g.club.Coins = "ÇINAR SK", 777
	g.clubChanged()
	if c := loadClub(g.clubPath()); c.Name != "ÇINAR SK" || c.Coins != 777 {
		t.Errorf("okunan: %s %d", c.Name, c.Coins)
	}
	if err := os.WriteFile(g.clubPath(), []byte("{bozuk"), 0o644); err != nil {
		t.Fatal(err)
	}
	if c := loadClub(g.clubPath()); c.Name != team.DefaultName {
		t.Error("bozuk dosyada yeni takım kurulmadı")
	}
	if _, err := os.Stat(g.clubPath() + ".bozuk"); err != nil {
		t.Error("bozuk dosya saklanmadı")
	}
}

func TestOnlySoloMatchesPay(t *testing.T) {
	for _, c := range []struct {
		choice int
		pays   bool
	}{{choiceMatch, true}, {choiceTwoPlayer, false}} {
		g := newGame()
		g.choice = c.choice
		g.startMatch()
		before := g.club.Coins
		g.match.Half, g.match.Phase = 2, sim.Playing
		g.match.Clock = g.match.HalfLength
		g.step([2]sim.Input{})
		g.step([2]sim.Input{}) // para iki kez verilmemeli
		if got := g.club.Coins > before; got != c.pays || g.club.Coins-before != g.reward.Coins {
			t.Errorf("seçim %d: %d -> %d, ödül %+v", c.choice, before, g.club.Coins, g.reward)
		}
	}
}

func TestRivalNeverWearsYourColour(t *testing.T) {
	for clr := 1; clr < len(team.Palette); clr++ {
		for range 30 {
			r := pickRival(team.Kit{Main: clr, Trim: 1, Keeper: 5})
			if contrast(paletteColor(clr), paletteColor(r.Kit.Main)) < 200 {
				t.Errorf("%d numaralı renge karşı %s seçildi", clr, r.Name)
			}
		}
	}
}

func TestChantStartsAndEnds(t *testing.T) {
	g := newGame()
	g.startMatch()
	g.match.Phase = sim.Playing
	for range chantEvery {
		g.crowd.update(g)
	}
	if g.crowd.started == 0 {
		t.Fatal("tezahürat başlamadı")
	}
	if g.crowd.chant == 0 {
		g.crowd.start(g, sim.Home, true)
	}
	for range 60 * 9 {
		g.crowd.update(g)
	}
	if g.crowd.chant != 0 {
		t.Error("tezahürat bitmedi")
	}
}
