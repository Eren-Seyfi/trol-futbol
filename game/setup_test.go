package game

import (
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"futbol/sim"
)

func (g *Game) clickSetup(i int) {
	g.clickOn(g.setupButtons()[i])
	g.updateSetup()
}

func TestSetupChoosesSavesAndPlays(t *testing.T) {
	g := newGame()
	g.file = filepath.Join(t.TempDir(), "ayarlar.json")
	g.accept()
	if g.screen != setupScreen || g.set.Rules != sim.DefaultRules || g.setup.focus != setupStart {
		t.Fatalf("ekran %d, ayar %+v", g.screen, g.set.Rules)
	}
	g.clickSetup(setupSave) // varsayılan zaten listede
	if !g.setup.bad || len(g.presets()) != 1 {
		t.Error("varsayılan ikinci kez kaydedildi")
	}
	g.clickSetup(setupLevel + int(sim.Hard))
	g.clickSetup(0) // oyuncu -
	g.clickSetup(3) // devre +
	g.clickSetup(5) // süre +
	g.clickSetup(7) // gol +
	want := sim.Rules{Players: 4, Halves: 3, Seconds: 120, Goals: 1}
	if g.set.Rules != want {
		t.Fatalf("ayar %+v, beklenen %+v", g.set.Rules, want)
	}
	g.clickSetup(setupSave)
	g.clickSetup(setupList) // varsayılana dön
	if g.set.Rules != sim.DefaultRules {
		t.Error("varsayılan seçilmedi")
	}
	if s := loadSettings(g.file); s.Saved[0] != want || s.Rules != sim.DefaultRules {
		t.Errorf("dosyada %+v", s.Saved)
	}
	g.clickSetup(setupList + 1)
	g.clickSetup(setupStart)
	if g.screen != matchScreen || g.match.Rules != want || len(g.match.Players) != 8 || g.set.Level != int(sim.Hard) {
		t.Errorf("maç %+v ile başladı", g.match.Rules)
	}
	g.openSetup(false)
	g.clickSetup(setupDelete)
	if len(g.presets()) != 1 || loadSettings(g.file).Saved != [savedRules]sim.Rules{} {
		t.Errorf("kayıt silinmedi: %+v", g.set.Saved)
	}
	if g.clickSetup(setupDelete); !g.setup.bad {
		t.Error("kayıtlı olmayan ayar silindi")
	}
	g.clickSetup(setupBack)
	if g.screen != menuScreen {
		t.Error("geri menüye dönmedi")
	}
}

func TestSetupFitsWhenFull(t *testing.T) {
	g := newGame()
	for i := range savedRules {
		g.set.Rules = sim.Rules{Players: 2 + i, Halves: 5, Seconds: 600}
		if why := g.canSave(); why != "" {
			t.Fatalf("%d. kayıt: %s", i+1, why)
		}
		g.openSetup(false)
		g.clickSetup(setupSave)
	}
	g.set.Rules.Goals = 10
	if g.canSave() == "" {
		t.Error("dolu listeye kayıt yapılabiliyor")
	}
	checkButtons(t, "maç ayarları", g.setupButtons())
	g.clickSetup(setupList + 3) // ortadakini sil: sıra bozulmadan boşluk kapanır
	g.clickSetup(setupDelete)
	if g.set.Saved[1].Players != 3 || g.set.Saved[2].Players != 5 || g.set.Saved[5] != (sim.Rules{}) {
		t.Errorf("silince sıra bozuldu: %+v", g.set.Saved)
	}
}

func TestRuleRowsStopAtTheEnds(t *testing.T) {
	for _, row := range ruleRows {
		r := sim.DefaultRules
		r.Crazy = true // son satır yalnızca trol modunda vardır
		r.Repair()
		n := 0
		for v, ok := row.next(&r, 1); ok; v, ok = row.next(&r, 1) {
			*row.at(&r) = v
			if n++; n > 20 {
				t.Fatalf("%s bitmiyor", row.name)
			}
		}
		if *row.at(&r) != row.options[len(row.options)-1] {
			t.Errorf("%s en büyük değere ulaşmadı: %d", row.name, *row.at(&r))
		}
		for v, ok := row.next(&r, -1); ok; v, ok = row.next(&r, -1) {
			*row.at(&r) = v
		}
		if *row.at(&r) != row.options[0] {
			t.Errorf("%s en küçük değere ulaşmadı", row.name)
		}
		fixed := r
		if fixed.Repair(); fixed != r {
			t.Errorf("%s: ekrandaki seçenek maçta değişiyor: %+v -> %+v", row.name, r, fixed)
		}
	}
	for want, r := range map[string]sim.Rules{
		"5'e 5, 2 x 1,5 dk":                sim.DefaultRules,
		"6'ya 6, 1 x 30 sn, 3 golde biter": {Players: 6, Halves: 1, Seconds: 30, Goals: 3},
		"2'ye 2, 4 x 10 dk":                {Players: 2, Halves: 4, Seconds: 600},
	} {
		if got := rulesText(r); got != want {
			t.Errorf("%q, beklenen %q", got, want)
		}
	}
}

// Her kişi sayısı çizilebilmeli: kart ve diziliş tablolarının dışına çıkılmaz.
func TestEveryTeamSizeDraws(t *testing.T) {
	for n := 2; n <= sim.MaxTeam; n++ {
		g := newGame()
		g.view = fit(1280, 720)
		g.set.Rules.Players = n
		g.startMatch()
		g.Draw(ebiten.NewImage(1280, 720))
		for i := range g.match.Players {
			g.card(&g.match.Players[i])
		}
	}
}

// Bekleme satırı yalnızca trol modunda görünür; seçilen süre maça geçer ve
// mod kapatılıp açılınca, dosyadan okununca unutulmaz.
func TestWaitRowBelongsToCrazyMode(t *testing.T) {
	g := newGame()
	g.file = filepath.Join(t.TempDir(), "ayarlar.json")
	g.accept()
	plus := 2*waitRow + 1
	if g.setupButtons()[plus].w != 0 {
		t.Fatal("bekleme süresi sakin maçta da soruluyor")
	}
	g.clickSetup(setupCrazy)
	if g.set.Rules.Wait != sim.EventWait {
		t.Fatalf("varsayılan bekleme %d", g.set.Rules.Wait)
	}
	checkButtons(t, "trol ayarları", g.setupButtons())
	g.clickSetup(plus)
	g.clickSetup(setupCrazy)
	if g.set.Rules != sim.DefaultRules {
		t.Errorf("mod kapanınca ayar varsayılana dönmedi: %+v", g.set.Rules)
	}
	g.clickSetup(setupCrazy)
	if want := "5'e 5, 2 x 1,5 dk, trol modu, 6 sn arayla"; g.set.Rules.Wait != 6 || rulesText(g.set.Rules) != want {
		t.Errorf("%q", rulesText(g.set.Rules))
	}
	if s := loadSettings(g.file); s.Rules.Wait != 6 || s.Wait != 6 {
		t.Errorf("dosyada %+v", s.Rules)
	}
	g.clickSetup(setupStart)
	if g.match.Rules.Wait != 6 || g.match.Phase != sim.Entrance {
		t.Errorf("maç %+v, evre %v", g.match.Rules, g.match.Phase)
	}
}

// Çıkışın her anı çizilebilmeli.
func TestEntranceDraws(t *testing.T) {
	g := newGame()
	g.view = fit(1280, 720)
	g.startMatch()
	n := 0
	for ; g.match.Phase == sim.Entrance; n++ {
		if g.step([2]sim.Input{}); n%15 == 0 {
			g.Draw(ebiten.NewImage(1280, 720))
		}
	}
	t.Logf("çıkış %.1f sn sürdü", float64(n)/60)
	if g.match.Phase != sim.Kickoff || n < 120 || n > 480 {
		t.Errorf("%d adım sonra evre %v", n, g.match.Phase)
	}
}
