package game

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/sfnt"

	"futbol/sim"
	"futbol/team"
)

func (g *Game) clickRival(i int) {
	g.clickOn(g.rivalButtons()[i])
	g.updateRival()
}

func TestChooseRivalAndPlay(t *testing.T) {
	g := newGame()
	g.file = filepath.Join(t.TempDir(), "ayarlar.json")
	g.accept()
	g.clickSetup(setupLevel + int(sim.Easy))
	g.clickSetup(setupRival)
	if g.screen != rivalScreen || g.rivalView.focus != rvRandom {
		t.Fatalf("ekran %d, odak %d", g.screen, g.rivalView.focus)
	}
	g.clickRival(int(team.Nations))
	g.clickRival(rvTeams + 2)
	if g.set.Rival != "BREZİLYA" || g.screen != rivalScreen {
		t.Fatalf("seçilen %q, ekran %d", g.set.Rival, g.screen)
	}
	g.clickRival(rvTeams + 2) // ikinci basış onaylar
	if g.screen != setupScreen {
		t.Fatal("seçili takıma basmak ekranı kapatmadı")
	}
	if s := loadSettings(g.file); s.Rival != "BREZİLYA" || s.Level != int(sim.Easy) {
		t.Errorf("dosyada %q, seviye %d", s.Rival, s.Level)
	}
	g.clickSetup(setupStart)
	away := &g.sides[sim.Away]
	if away.name != "BREZİLYA" || away.cards[4].Name != "Raphinha" {
		t.Errorf("sahada %s, %q", away.name, away.cards[4].Name)
	}
	g.startMatch() // tekrar oynayınca rakip aynı kalır
	if g.rival.Name != "BREZİLYA" {
		t.Error("rövanşta rakip değişti")
	}

	g.openMenu()
	g.openSetup(false)
	g.clickSetup(setupRival)
	if g.rivalView.tab != int(team.Nations) || g.rivalView.focus != rvTeams+2 {
		t.Error("ekran seçili rakiple açılmadı")
	}
	g.clickRival(rvRandom)
	g.clickRival(rvDone)
	if g.set.Rival != "" || g.screen != setupScreen {
		t.Error("rastgele rakibe dönülemedi")
	}
}

func TestRivalAndSetupScreensFitAndAreReachable(t *testing.T) {
	g := newGame()
	lists := map[string][]button{}
	for tab, name := range team.KindNames {
		g.rivalView.tab = tab
		lists["rakip "+name] = g.rivalButtons()
	}
	for _, online := range []bool{false, true} {
		for _, g.choice = range []int{choiceMatch, choiceTwoPlayer} {
			g.openSetup(online)
			lists["kurma "+choiceName[g.choice]+map[bool]string{true: " online"}[online]] = g.setupButtons()
		}
	}
	g.setCrazy(true)
	g.openSetup(false)
	lists["kurma trol"] = g.setupButtons()
	lists["eşyalar"] = itemButtons()
	for name, list := range lists {
		checkButtons(t, name, list)
		visible := 0
		for _, b := range list {
			if b.w > 0 {
				visible++
			}
		}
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
		if len(seen) != visible {
			t.Errorf("%s: %d düğmeden %d tanesine ulaşılıyor", name, visible, len(seen))
		}
	}
}

// Seçilen takım seninle aynı renkteyse yedek formasıyla çıkar.
func TestChosenRivalStaysDistinct(t *testing.T) {
	g := newGame()
	for _, r := range team.Rivals {
		g.set.Rival = r.Name
		for clr := 1; clr < len(team.Palette); clr++ {
			g.club.Kit.Main = clr
			g.dress()
			if contrast(g.sides[0].main(), g.sides[1].main()) < 200 {
				t.Errorf("%s, %d numaralı renkle karışıyor", r.Name, clr)
			}
		}
	}
}

func TestScorerIsNamed(t *testing.T) {
	g := newGame()
	g.set.Rival = "GALATASARAY"
	g.startMatch()
	striker := slices.IndexFunc(g.match.Players, func(p sim.Player) bool { return p.Team == sim.Away && p.Slot == 4 })
	score := func(by sim.Team) string {
		g.prevPhase, g.match.Phase, g.match.Owner = sim.Playing, sim.Playing, striker
		g.settle()
		g.match.Owner, g.match.Phase, g.match.LastScorer = -1, sim.GoalScored, by
		g.settle()
		return g.scorer
	}
	if got := score(sim.Away); got != "Victor Osimhen" {
		t.Errorf("golcü %q", got)
	}
	if got := score(sim.Home); got != "" {
		t.Errorf("kendi kalesine atan golcü yazıldı: %q", got)
	}
}

func TestBrokenLevelAndRivalAreRepaired(t *testing.T) {
	s := defaults
	s.Level, s.Rival = 9, "YOK BÖYLE TAKIM"
	if s.repair(); s != defaults {
		t.Errorf("onarılmadı: %d %q", s.Level, s.Rival)
	}
}

// Yazı tipinde olmayan harf kutu olarak görünürdü.
func TestFontHasEveryName(t *testing.T) {
	f, err := sfnt.Parse(gobold.TTF)
	if err != nil {
		t.Fatal(err)
	}
	var b sfnt.Buffer
	for _, r := range team.Rivals {
		names := r.Name
		for _, c := range r.Cards {
			names += c.Name
		}
		for _, ch := range strings.ReplaceAll(names, " ", "") {
			if i, err := f.GlyphIndex(&b, ch); err != nil || i == 0 {
				t.Errorf("%s: %q yazı tipinde yok", r.Name, ch)
			}
		}
	}
}

func TestCrowdIsMixed(t *testing.T) {
	var women, men, kids int
	tones := map[int]bool{}
	for i, p := range people {
		tones[p.skin] = true
		switch {
		case p.child:
			kids++
		case p.woman:
			women++
		default:
			men++
		}
		if p.skin >= len(skins) || p.hair >= len(hairs) || p.cut > cutGrandpa {
			t.Errorf("%d. taraftarın görünüşü tabloda yok: %+v", i, p)
		}
		if slices.Contains(people[:i], p) {
			t.Errorf("%d. taraftar ikinci kez var", i)
		}
	}
	if women < 8 || men < 8 || kids < 5 || len(tones) != len(skins) {
		t.Errorf("kadın %d, erkek %d, çocuk %d, ten %d", women, men, kids, len(tones))
	}
	// Her tip her duruşta çizilebilmeli.
	g := newGame()
	g.view = fit(1280, 720)
	g.Draw(ebiten.NewImage(1280, 720))
	for k := range lookKinds {
		for p := range pose(poseCount) {
			g.crowd.fan(g, sim.Home, k, p)
		}
	}
}
