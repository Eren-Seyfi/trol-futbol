package game

import (
	"path/filepath"
	"slices"
	"testing"

	"futbol/sim"
	"futbol/team"
)

// finishAt sahadaki maçı verilen skorla bitirir.
func (g *Game) finishAt(score [2]int) {
	g.match.Score = score
	g.match.Half, g.match.Phase = g.match.Rules.Halves, sim.Playing
	g.match.Clock = g.match.HalfLength
	g.step([2]sim.Input{})
}

func TestLeagueMatchFillsTheTable(t *testing.T) {
	g := newGame()
	g.file = filepath.Join(t.TempDir(), "ayarlar.json")
	g.set.Rival = "BREZİLYA" // ligde senin seçimin değil fikstür geçerli
	g.choice = choiceLeague
	g.accept()
	if g.screen != leagueScreen {
		t.Fatalf("ekran %d", g.screen)
	}
	press := func(i int) {
		g.clickOn(g.buttons()[i])
		g.updateLeague()
	}
	press(leaguePlay)
	want := g.club.League.Next().Name
	if g.screen != setupScreen || g.rivalName() != want {
		t.Fatalf("ekran %d, rakip %q", g.screen, g.rivalName())
	}
	g.clickOn(g.setupButtons()[setupRival])
	if g.updateSetup(); g.screen != setupScreen || !g.setup.bad {
		t.Error("lig maçında rakip değiştirilebiliyor")
	}
	g.clickOn(g.setupButtons()[setupStart])
	if g.updateSetup(); g.sides[sim.Away].name != want || g.humans != 1 {
		t.Fatalf("sahadaki rakip %q, beklenen %q", g.sides[sim.Away].name, want)
	}
	coins := g.club.Coins
	g.finishAt([2]int{3, 1})
	g.step([2]sim.Input{}) // hafta iki kez kapanmamalı
	l := g.club.League
	if l.Week() != 1 || g.club.Coins <= coins {
		t.Fatalf("%d hafta oynandı", l.Week())
	}
	for _, r := range l.Table() {
		if r.Team == 0 && (r.Won != 1 || r.For != 3 || r.Against != 1) {
			t.Errorf("tablodaki satırın %+v", r)
		}
	}
	if g.sides[sim.Away].name != want {
		t.Error("maç bitince ekrandaki rakip değişti")
	}
	g.resultAge = resultDelay
	g.clickOn(g.buttons()[panelMain])
	if g.updateMatch(false); g.screen != leagueScreen || g.league {
		t.Errorf("maç sonu düğmesi %d numaralı ekranı açtı", g.screen)
	}
	if saved := loadClub(g.clubPath()).League; saved == nil || saved.Week() != 1 {
		t.Error("lig kaydedilmedi")
	}
	press(leagueBack)
	if g.choice = choiceMatch; g.rivalName() != "BREZİLYA" {
		t.Error("ligden çıkınca seçtiğin rakip unutuldu")
	}
	g.startMatch()
	if g.finishAt([2]int{1, 0}); l.Week() != 1 {
		t.Error("lig dışı maç tabloya yazıldı")
	}
}

// Önde olsan da lig maçından çıkmak 3-0 yenilgidir; normal maçtan çıkmak değildir.
func TestLeavingALeagueMatchIsAForfeit(t *testing.T) {
	g := newGame()
	g.file = filepath.Join(t.TempDir(), "ayarlar.json")
	for week := range 2 { // biri içeride, biri deplasmanda
		g.openLeague()
		g.league = true
		g.startMatch()
		g.match.Score, g.paused = [2]int{5, 0}, true
		coins := g.club.Coins
		g.clickOn(g.buttons()[panelMenu])
		g.updateMatch(false)
		l := g.club.League
		if l.Week() != week+1 || g.screen != leagueScreen || g.league || g.club.Coins != coins || g.club.Lost != week+1 {
			t.Fatalf("%d. çıkış: hafta %d, ekran %d, yenilgi %d, para %+d", week+1, l.Week(), g.screen, g.club.Lost, g.club.Coins-coins)
		}
		me := l.Table()[l.Place(0)-1]
		if me.Lost != week+1 || me.For != 0 || me.Against != 3*(week+1) || !l.Results[week][0].Forfeit {
			t.Errorf("tablodaki satırın %+v", me)
		}
	}
	if saved := loadClub(g.clubPath()).League; saved == nil || saved.Week() != 2 || !saved.Results[1][0].Forfeit {
		t.Error("hükmen yenilgi kaydedilmedi")
	}
	g.openMenu()
	g.startMatch()
	g.paused = true
	g.clickOn(g.buttons()[panelMenu])
	if g.updateMatch(false); g.club.League.Week() != 2 || g.club.Lost != 2 || g.screen != menuScreen {
		t.Error("lig dışı maçtan çıkmak yenilgi sayıldı")
	}
}

// Pencere kapanırken yalnızca süren lig maçı yenilgi yazılır.
func TestClosingOnlyForfeitsARunningLeagueMatch(t *testing.T) {
	g := newGame()
	weeks := func() int { return g.club.League.Week() }
	g.openLeague()
	g.league = true
	g.openSetup(false)
	if g.abandon() || weeks() != 0 {
		t.Error("maç başlamadan kapatmak yenilgi sayıldı")
	}
	g.startMatch()
	g.paused = true
	g.openSettings() // duraklatmadan açılan ayarlarda da maç sürüyor
	if !g.abandon() || weeks() != 1 || g.club.Lost != 1 {
		t.Error("süren maçı kapatmak yenilgi sayılmadı")
	}
	g.openLeague()
	g.league = true
	g.startMatch()
	g.finishAt([2]int{2, 0})
	if g.abandon() || weeks() != 2 || g.club.Won != 1 {
		t.Error("biten maçın sonucu kapatınca değişti")
	}
	g.openMenu()
	g.startMatch()
	if g.abandon() || weeks() != 2 {
		t.Error("lig dışı maçı kapatmak yenilgi sayıldı")
	}
}

func TestSeasonEndsAndRestarts(t *testing.T) {
	g := newGame()
	g.sampleLeague(team.LeagueWeeks-1, leagueTable)
	g.league = true
	g.startMatch()
	coins := g.club.Coins
	g.finishAt([2]int{2, 0})
	l := g.club.League
	if !l.Over() || l.Prize == 0 || g.club.Coins-coins != g.reward.Coins {
		t.Errorf("sezon ödülü %d, kazanılan %d, gösterilen %d", l.Prize, g.club.Coins-coins, g.reward.Coins)
	}
	g.openLeague()
	g.clickOn(g.buttons()[leaguePlay])
	if g.updateLeague(); g.club.League.Season != 2 || g.screen != leagueScreen {
		t.Error("yeni sezon başlamadı")
	}
}

func TestLeagueWeeksCanBeBrowsed(t *testing.T) {
	g := newGame()
	g.openLeague()
	for tab := range leaguePlay {
		g.leagueView.tab = tab
		checkButtons(t, "lig", g.leagueButtons())
	}
	g.leagueView.tab = leagueScores
	for _, c := range []struct{ button, want int }{{leagueNext, 1}, {leaguePrev, 0}, {leaguePrev, team.LeagueWeeks - 1}, {leagueNext, 0}} {
		g.clickOn(g.leagueButtons()[c.button])
		if g.updateLeague(); g.leagueView.week != c.want {
			t.Errorf("hafta %d, beklenen %d", g.leagueView.week, c.want)
		}
	}
}

func TestGoalsAreListed(t *testing.T) {
	g := newGame()
	g.startMatch()
	score := func(owner int, by sim.Team, clock float64) {
		g.prevPhase, g.match.Phase, g.match.Owner = sim.Playing, sim.Playing, owner
		g.settle()
		g.match.Owner, g.match.Phase, g.match.LastScorer, g.match.Clock = -1, sim.GoalScored, by, clock
		g.settle()
		g.settle() // aynı gol bir kez yazılmalı
	}
	score(4, sim.Home, 0)
	score(4, sim.Home, g.match.HalfLength)
	score(4, sim.Away, g.match.HalfLength)
	if len(g.goals) != 3 || g.goals[0].Minute != 1 || g.goals[1].Minute != 45 || g.goals[0].Who == "" || !g.goals[2].Own || !g.goals[2].Away {
		t.Fatalf("goller %+v", g.goals)
	}
	if got := goalLines(g.goals, false); len(got) != 1 || got[0] != g.goals[0].Who+" 1', 45'" {
		t.Errorf("satırlar %q", got)
	}
	if got := goalLines(g.goals, true); len(got) != 1 || got[0] != "Kendi kalesine 45'" {
		t.Errorf("satırlar %q", got)
	}
	if got := goalLines(slices.Repeat([]team.Goal{{Who: "Ali", Minute: 7}}, 6), false); len(got) != 1 || got[0] != "Ali (6 gol)" {
		t.Errorf("satırlar %q", got)
	}
	if g.startMatch(); len(g.goals) != 0 {
		t.Error("yeni maçta eski goller duruyor")
	}
}
