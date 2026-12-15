package sim

import "testing"

// Takımlar tünelden çıkıp tam santradaki yerlerine varmalı.
func TestTeamsWalkOutOfTheTunnel(t *testing.T) {
	for n := 2; n <= MaxTeam; n++ {
		m := NewMatch(Normal, 1, 3)
		m.SetRules(Rules{Players: n, Halves: 1, Seconds: 60})
		want := make([]Vec, len(m.Players))
		for i := range m.Players {
			want[i] = m.Players[i].Pos
		}
		m.Enter()
		guest := NewMatch(Normal, 2, 9)
		guest.SetRules(m.Rules)
		seen := map[int]bool{}
		last := append([]Player(nil), m.Players...)
		steps := 0
		for ; m.Phase == Entrance; steps++ {
			m.Step([2]Input{})
			for i := range m.Players {
				p, was := &m.Players[i], &last[i]
				if p.Out == OnPitch && !seen[i] {
					if seen[i] = true; p.Pos.Dist(Tunnel) > 60 {
						t.Fatalf("%d. oyuncu tünelden çıkmadı: %v", i, p.Pos)
					}
				}
				if d := p.Pos.Dist(was.Pos); d > walkRun*DT+0.01 {
					t.Fatalf("%d. oyuncu %v noktasından sıçradı (%.1f)", i, was.Pos, d)
				}
			}
			copy(last, m.Players)
			if err := guest.LoadState(m.AppendState(nil)); err != nil || guest.Phase != m.Phase {
				t.Fatalf("online görüntü: %v", err)
			}
			if steps > 60*9 {
				t.Fatal("çıkış bitmiyor")
			}
		}
		if len(seen) != 2*n || m.Phase != Kickoff || m.Clock != 0 || m.Owner < 0 || steps < 60*2 {
			t.Errorf("%d kişi: %d oyuncu çıktı, evre %v, %d adım", n, len(seen), m.Phase, steps)
		}
		for i := range m.Players {
			if m.Players[i].Pos != want[i] {
				t.Errorf("%d. oyuncu yerinde değil", i)
			}
		}
	}
}

func TestEntranceIsSkippedWhenEveryHumanAgrees(t *testing.T) {
	m := NewMatch(Normal, 2, 3)
	m.Enter()
	m.Step([2]Input{{Shoot: true}})
	if m.Step([2]Input{}); m.Phase != Entrance {
		t.Fatal("tek oyuncu ikisi adına atladı")
	}
	if m.Step([2]Input{{}, {Pass: true}}); m.Phase != Kickoff {
		t.Fatal("ikisi de istedi ama atlanmadı")
	}
	for i := range m.Players {
		if p := &m.Players[i]; p.Out != OnPitch || p.Pos.Y < PlayerR {
			t.Errorf("%d. oyuncu tünelde kaldı", i)
		}
	}
}
