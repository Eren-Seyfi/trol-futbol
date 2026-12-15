package sim

import "testing"

func lineupOf(v int, t Trait) (l Lineup) {
	for i := range l.Sheets {
		l.Sheets[i] = Sheet{Ratings{v, v, v, v, v, v}, t}
	}
	return l
}

// goals iki kadroyu gösteri maçlarında karşılaştırır.
func goals(home, away Lineup, matches int) (h, a int) {
	for seed := range matches {
		m := NewMatch(Normal, 0, uint64(seed))
		m.SetLineup(Home, home)
		m.SetLineup(Away, away)
		for m.Phase != FullTime {
			m.Step([2]Input{})
		}
		h, a = h+m.Score[Home], a+m.Score[Away]
	}
	return h, a
}

func TestNeutralTalentChangesNothing(t *testing.T) {
	want := talent{speed: 1, sprint: 1, carry: 0.9, drain: 1, shot: 1, charge: 1, aim: 1, pass: 1, recover: 1, save: 1, react: 1, keeper: 1}
	if got := NeutralLineup().Sheets[0].talent(); got != want {
		t.Errorf("nötr oyuncu: %+v", got)
	}
}

func TestBetterTeamScoresMore(t *testing.T) {
	strong, weak := goals(lineupOf(88, NoTrait), lineupOf(66, NoTrait), 30)
	t.Logf("88'lik takım %d, 66'lık takım %d gol", strong, weak)
	if strong < 2*weak {
		t.Errorf("güçlü takım yeterince üstün değil: %d - %d", strong, weak)
	}
}

func TestEveryTraitChangesTheTalent(t *testing.T) {
	plain := Sheet{Ratings: NeutralLineup().Sheets[0].Ratings}
	for k := NoTrait + 1; k < TraitCount; k++ {
		if s := (Sheet{plain.Ratings, k}); s.talent() == plain.talent() {
			t.Errorf("%d numaralı yeteneğin etkisi yok", k)
		}
	}
}

func TestExtremeRatingsStayPlayable(t *testing.T) {
	for k := NoTrait; k < TraitCount; k++ {
		for _, v := range []int{1, 99} {
			g := Sheet{Ratings{v, v, v, v, v, v}, k}.talent()
			for _, f := range []float64{g.speed, g.sprint, g.carry, g.drain, g.shot, g.charge, g.aim, g.pass, g.recover, g.save, g.react, g.keeper} {
				if f < 0.2 || f > 2.5 {
					t.Errorf("yetenek %d, puan %d: çarpan %.2f", k, v, f)
				}
			}
		}
	}
}

func TestShapesPlayMatches(t *testing.T) {
	for s := Shape(0); s < ShapeCount; s++ {
		l := NeutralLineup()
		l.Shape = s
		h, a := goals(l, NeutralLineup(), 20)
		t.Logf("diziliş %d: %d - %d", s, h, a)
		if h == 0 || a > 4*h {
			t.Errorf("diziliş %d oynanabilir değil: %d - %d", s, h, a)
		}
	}
}
