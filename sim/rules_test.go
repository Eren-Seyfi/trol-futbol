package sim

import "testing"

func withRules(r Rules, humans int, seed uint64) *Match {
	m := NewMatch(Normal, humans, seed)
	m.SetRules(r)
	return m
}

// Her kişi sayısında ve dizilişte maç takılmadan, çökmeden bitmeli; bilgisayar
// kendi kendine oynarken skorlar makul olmalı.
func TestEveryTeamSizePlays(t *testing.T) {
	for n := 2; n <= MaxTeam; n++ {
		var goals, played [3]int
		for seed := range uint64(60) {
			humans := int(seed % 3)
			m := withRules(Rules{Players: n, Halves: 2, Seconds: 90}, humans, seed)
			if len(m.Players) != 2*n {
				t.Fatalf("%d kişilik maçta %d oyuncu var", n, len(m.Players))
			}
			for side := range Away + 1 {
				l := NeutralLineup()
				l.Shape = Shape(seed/3) % ShapeCount
				m.SetLineup(side, l)
			}
			playOut(t, m, func(m *Match) Input {
				if humans == 0 {
					return Input{}
				}
				in := simpleHuman(m, Home)
				in.Pass = in.Pass || m.rng.IntN(60) == 0
				return in
			})
			goals[humans] += m.Score[0] + m.Score[1]
			played[humans]++
		}
		avg := float64(goals[0]) / float64(played[0])
		t.Logf("%d kişi: bilgisayar maçında ortalama %.1f gol", n, avg)
		if avg < 0.5 || avg > 12 {
			t.Errorf("%d kişi: maç başına %.1f gol", n, avg)
		}
	}
}

func TestHalvesAndGoalLimit(t *testing.T) {
	for halves := 1; halves <= 4; halves++ {
		m := withRules(Rules{Players: 5, Halves: halves, Seconds: 20}, 0, 3)
		whistles := 0
		for m.Phase != FullTime {
			m.Step([2]Input{})
			if m.Phase == Kickoff && m.Clock == 0 && m.Half > 1 && m.Score == [2]int{} {
				if want := Team((m.Half - 1) % 2); m.Players[m.Owner].Team != want {
					t.Fatalf("%d. devreyi yanlış takım başlattı", m.Half)
				}
			}
			for _, e := range m.Events {
				if e.Kind == EvHalfWhistle {
					whistles++
				}
			}
		}
		if m.Half != halves || whistles != halves-1 || m.Played() != float64(20*halves) {
			t.Errorf("%d devre: %d. devrede bitti, %d ara, %v sn", halves, m.Half, whistles, m.Played())
		}
	}

	m := withRules(Rules{Players: 5, Halves: 2, Seconds: 90, Goals: 2}, 0, 1)
	full := 0
	for range 60 * 60 {
		if m.Phase == Playing {
			m.ForceGoal(Away)
		}
		m.Step([2]Input{})
		for _, e := range m.Events {
			if e.Kind == EvFullWhistle {
				full++
			}
		}
	}
	if m.Phase != FullTime || m.Score != [2]int{0, 2} || full != 1 {
		t.Errorf("gol sınırı: evre %v, skor %v, %d bitiş düdüğü", m.Phase, m.Score, full)
	}
}

func TestRulesAreRepaired(t *testing.T) {
	var empty Rules
	if empty.Repair(); empty != DefaultRules {
		t.Errorf("boş kurallar %+v oldu", empty)
	}
	wild := Rules{Players: 1 << 30, Halves: -4, Seconds: 1, Goals: -1}
	if wild.Repair(); wild != (Rules{Players: MaxTeam, Halves: 1, Seconds: 1}) {
		t.Errorf("uydurma kurallar %+v oldu", wild)
	}
}

func TestSnapshotFollowsTeamSize(t *testing.T) {
	r := Rules{Players: 7, Halves: 3, Seconds: 15}
	host, guest, other := withRules(r, 2, 1), withRules(r, 2, 2), NewMatch(Normal, 2, 2)
	for host.Phase != FullTime {
		host.Step([2]Input{})
		state := host.AppendState(nil)
		if err := guest.LoadState(state); err != nil {
			t.Fatal(err)
		}
		if other.LoadState(state) == nil {
			t.Fatal("beş kişilik maç yedi kişiliğin görüntüsünü kabul etti")
		}
	}
	if guest.Half != 3 || guest.Players[13].Pos.Dist(host.Players[13].Pos) > 0.01 {
		t.Errorf("konuk geride kaldı: %d. devre", guest.Half)
	}
}
