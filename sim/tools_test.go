package sim

import "testing"

func toolMatch() *Match {
	m := NewMatch(Normal, 1, 3)
	for m.Phase != Playing {
		m.Step([2]Input{})
	}
	return m
}

func TestForceGoal(t *testing.T) {
	for _, side := range []Team{Home, Away} {
		m := toolMatch()
		if !m.ForceGoal(side) {
			t.Fatal("oyun sürerken gol araçla atılamadı")
		}
		m.Step([2]Input{})
		if m.Score[side] != 1 || m.Score[side.Other()] != 0 || m.Phase != GoalScored || m.LastScorer != side {
			t.Errorf("takım %d: skor %v, evre %v", side, m.Score, m.Phase)
		}
		if m.ForceGoal(side) {
			t.Error("sevinç sırasında ikinci gol atılabildi")
		}
	}
}

func TestEndHalfAndStoppedClock(t *testing.T) {
	m := toolMatch()
	m.ClockStopped = true
	at := m.Clock
	for range 120 {
		m.Step([2]Input{})
	}
	if m.Clock != at {
		t.Errorf("saat durmadı: %v -> %v", at, m.Clock)
	}
	m.EndHalf() // saat dururken de çalışır
	if m.Step([2]Input{}); m.Phase != HalfTime {
		t.Fatalf("ilk devre bitmedi: %v", m.Phase)
	}
	for m.Phase != Playing {
		m.Step([2]Input{})
	}
	m.EndHalf()
	if m.Step([2]Input{}); m.Phase != FullTime {
		t.Errorf("maç bitmedi: %v", m.Phase)
	}
}

func TestFrozenTeamStaysAndGiveBall(t *testing.T) {
	m := toolMatch()
	m.Frozen[Away] = true
	for range 60 { // koşan oyuncular dursun
		m.Step([2]Input{})
	}
	before := m.Players
	for range 300 {
		m.GiveBall(Home)
		m.Step([2]Input{})
		if m.Owner >= 0 && m.Players[m.Owner].Team == Away {
			t.Fatal("donmuş takım topu aldı")
		}
	}
	for i, p := range m.Players {
		if p.Team == Away && p.Pos.Dist(before[i].Pos) > 2*PlayerR {
			t.Errorf("donmuş %d numara yürüdü", p.Slot+1)
		}
	}
	if m.Owner != m.Controlled[Home] {
		t.Errorf("top insanda değil: %d", m.Owner)
	}
	m.Frozen[Away] = false
	for range 30 {
		m.Step([2]Input{})
	}
	if p := m.Players[m.index(Away, 4)]; p.Stun > 0 {
		t.Error("bırakılan takım donuk kaldı")
	}
}
