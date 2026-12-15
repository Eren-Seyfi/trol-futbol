package team

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"testing"
)

func testLeague(seed uint64) (*Club, *League, *rand.Rand) {
	c, rng := New(), rand.New(rand.NewPCG(seed, 1))
	return c, c.OpenLeague(rng), rng
}

func TestEveryPairMeetsOnce(t *testing.T) {
	_, l, _ := testLeague(1)
	met, home := map[[2]int]int{}, map[int]int{}
	for week := range LeagueWeeks {
		seen := map[int]bool{}
		for i, f := range l.Games(week) {
			if i == 0 && f.Home != 0 && f.Away != 0 {
				t.Errorf("%d. hafta: ilk maç senin değil", week)
			}
			seen[f.Home], seen[f.Away] = true, true
			met[[2]int{min(f.Home, f.Away), max(f.Home, f.Away)}]++
			home[f.Home]++
		}
		if len(seen) != LeagueSize {
			t.Errorf("%d. haftada %d takım oynuyor", week, len(seen))
		}
	}
	if len(met) != LeagueSize*(LeagueSize-1)/2 {
		t.Errorf("%d farklı eşleşme var", len(met))
	}
	for i := range LeagueSize {
		if home[i] < 6 || home[i] > 7 {
			t.Errorf("%d. takım %d kez ev sahibi", i, home[i])
		}
	}
}

func TestLeagueTableAddsUp(t *testing.T) {
	c, l, rng := testLeague(2)
	coins := c.Coins
	for week := range LeagueWeeks {
		if r := l.Next(); r == nil {
			t.Fatalf("%d. haftada rakip yok", week)
		}
		// Her maç 2-1 kazanılır; deplasmanda da senin gollerin senin olmalı.
		c.PlayWeek([]Goal{{Who: "Ali", Minute: 3}, {Away: true, Who: "Veli", Minute: 9}, {Who: "Ali", Minute: 80}}, rng)
	}
	rows := l.Table()
	me := rows[0]
	if me.Team != 0 || me.Won != LeagueWeeks || me.Points() != 39 || me.For != 26 || me.Against != 13 || len(me.Form) != formLength {
		t.Errorf("bütün maçları kazanan takım: %+v", me)
	}
	diff, goals := 0, 0
	for i, r := range rows {
		diff += r.Diff()
		goals += r.For
		if r.Played() != LeagueWeeks {
			t.Errorf("%d. takım %d maç oynadı", r.Team, r.Played())
		}
		if i > 0 && rows[i-1].Points() < r.Points() {
			t.Error("tablo sıralı değil")
		}
	}
	if diff != 0 {
		t.Errorf("averajların toplamı %d", diff)
	}
	if avg := float64(goals) / (LeagueWeeks * LeagueSize / 2); avg < 2 || avg > 4 {
		t.Errorf("maç başına %.1f gol", avg)
	}
	if !l.Over() || l.Next() != nil || l.Titles != 1 || c.Coins != coins+prizes[0] {
		t.Errorf("sezon sonu: %d şampiyonluk, %d para", l.Titles, c.Coins-coins)
	}
	if s := l.Scorers()[0]; s != (Scorer{"Ali", 0, 26}) {
		t.Errorf("gol kralı %+v", s)
	}
	if c.PlayWeek(nil, rng); l.Week() != LeagueWeeks {
		t.Error("biten sezona maç eklendi")
	}
	c.NextSeason(rng)
	if l = c.League; l.Season != 2 || l.Week() != 0 || l.Titles != 1 {
		t.Errorf("yeni sezon %+v", l)
	}
}

// Güçlü takımlar uzun vadede üstte bitmeli ama her sezon aynı olmamalı.
func TestStrongerTeamsFinishHigher(t *testing.T) {
	strong, weak := 0, 0
	winners := map[string]bool{}
	for seed := range uint64(60) {
		c, l, rng := testLeague(seed)
		for range LeagueWeeks {
			c.PlayWeek(nil, rng)
		}
		for i := range l.Teams {
			if r := l.Rival(i); r != nil && r.Name == "REAL MADRID" {
				strong += l.Place(i)
			} else if r != nil && !r.Real() {
				weak += l.Place(i)
			}
		}
		winners[l.Teams[l.Table()[0].Team]] = true
	}
	if strong >= weak || len(winners) < 3 {
		t.Errorf("ortalama sıra: güçlü %.1f, zayıf %.1f; %d farklı şampiyon", float64(strong)/60, float64(weak)/60, len(winners))
	}
}

func TestScorersSkipOwnGoalsAndDogHasNoTeam(t *testing.T) {
	c, l, rng := testLeague(3)
	c.PlayWeek([]Goal{{Who: "Ali", Own: true}, {Who: DogName}, {Who: DogName, Away: true}}, rng)
	dog := 0
	for _, s := range l.Scorers() {
		if s.Name == "Ali" {
			t.Error("kendi kalesine atılan gol sayıldı")
		}
		if s.Name == DogName {
			if dog = s.Goals; s.Team != -1 {
				t.Error("köpeğin takımı var")
			}
		}
	}
	if dog != 2 {
		t.Errorf("köpek %d gol attı", dog)
	}
}

func TestLeagueSurvivesSavingAndBadSavesReset(t *testing.T) {
	c, _, rng := testLeague(4)
	c.PlayWeek([]Goal{{Who: "Ali", Minute: 5}}, rng)
	load := func(change func(*League)) *League {
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		o := &Club{}
		if err := json.Unmarshal(data, o); err != nil {
			t.Fatal(err)
		}
		change(o.League)
		o.Repair()
		return o.League
	}
	if l := load(func(*League) {}); l == nil || !reflect.DeepEqual(l.Table(), c.League.Table()) {
		t.Error("kayıttan sonra lig değişti")
	}
	for name, change := range map[string]func(*League){
		"olmayan takım": func(l *League) { l.Teams[3] = "YOK" },
		"çift takım":    func(l *League) { l.Teams[3] = l.Teams[4] },
		"eksik takım":   func(l *League) { l.Teams = l.Teams[:5] },
		"yanlış maç":    func(l *League) { l.Results[0][2].Home = 99 },
	} {
		if load(change) != nil {
			t.Errorf("%s: bozuk lig silinmedi", name)
		}
	}
}
