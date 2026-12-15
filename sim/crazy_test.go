package sim

import (
	"math"
	"testing"
)

var crazyRules = Rules{Players: 5, Halves: 2, Seconds: 90, Crazy: true}

func crazyMatch(humans int, seed uint64) *Match {
	m := NewMatch(Normal, humans, seed)
	m.SetRules(crazyRules)
	return m
}

func (m *Match) playing() *Match {
	for m.Phase != Playing {
		m.Step([2]Input{})
	}
	return m
}

// Trol modunun bütün parçaları bir maçta görülmeli ama oyun oynanır kalmalı.
func TestCrazyMatchIsCrazyButPlayable(t *testing.T) {
	const matches = 12
	seen, goals, downs, hurts := map[EventKind]int{}, 0, 0, 0
	caught, downTime, steps := 0, 0, 0
	for seed := range uint64(matches) {
		m := crazyMatch(0, seed+1)
		before := map[int]bool{}
		for m.Phase != FullTime {
			was := [MaxRunners]bool{}
			for k := range m.Runners {
				was[k] = m.Runners[k].Caught
			}
			m.Step([2]Input{})
			for _, e := range m.Events {
				seen[e.Kind]++
			}
			for i := range m.Players {
				p := &m.Players[i]
				if p.Down > 0 {
					downTime++
				}
				if down := p.Down > 0; down && !before[i] {
					downs++
					if p.Hurt > 0 {
						hurts++
					}
				}
				before[i] = p.Down > 0
				if p.Pos.X < PlayerR-0.01 || p.Pos.X > FieldW-PlayerR+0.01 || math.IsNaN(p.Pos.X) {
					t.Fatalf("oyuncu sahadan çıktı: %v", p.Pos)
				}
			}
			for k := range m.Runners {
				if m.Runners[k].Caught && !was[k] {
					caught++
				}
			}
			if steps++; steps > matches*60*60*20 {
				t.Fatal("maç bitmiyor")
			}
		}
		goals += m.Score[0] + m.Score[1]
	}
	t.Logf("maç başına: %.1f gol, %.1f yere düşme, %.1f sakatlık, %.1f yakalanan, olaylar %v; yerde geçen süre %%%.1f",
		float64(goals)/matches, float64(downs)/matches, float64(hurts)/matches, float64(caught)/matches, seen, 100*float64(downTime)/float64(steps*10))
	for _, k := range []EventKind{EvBonk, EvSplat, EvSlip, EvTrick, EvInvade} {
		if seen[k] < matches/2 {
			t.Errorf("%d numaralı olay neredeyse hiç olmuyor: %d", k, seen[k])
		}
	}
	if caught == 0 || hurts == 0 {
		t.Error("görevli kimseyi yakalamadı ya da kimse sakatlanmadı")
	}
	if goals < matches/2 || goals > matches*12 {
		t.Errorf("%d maçta %d gol", matches, goals)
	}
	if share := float64(downTime) / float64(steps*10); share > 0.2 {
		t.Errorf("oyuncular zamanın %%%.0f'ını yerde geçiriyor", share*100)
	}
}

func TestNothingCrazyInANormalMatch(t *testing.T) {
	m := NewMatch(Normal, 1, 4)
	for m.Phase != FullTime {
		m.Step([2]Input{{Trick: true}})
		if m.Craze != (Craze{}) {
			t.Fatal("normal maçta trol modu çalıştı")
		}
		for _, e := range m.Events {
			if e.Kind > EvGoal {
				t.Fatalf("normal maçta %d olayı", e.Kind)
			}
		}
	}
}

func TestThrownItemKnocksPlayerDown(t *testing.T) {
	m := crazyMatch(2, 3).playing()
	i := m.Controlled[Home]
	if m.Owner != i {
		m.take(i)
	}
	m.Items[0] = Item{Kind: Slipper, From: Vec{200, standY}, To: m.Players[i].Pos, Age: 0.99, Flight: 1}
	m.Step([2]Input{})
	p := &m.Players[i]
	if p.Down <= 0 || p.Stun <= 0 || m.Owner == i {
		t.Fatalf("terlik etkisiz: yerde %v, top %d", p.Down, m.Owner)
	}
	if m.knock(i, 1) {
		t.Error("yerdeki oyuncu ikinci kez düştü")
	}
	m.Step([2]Input{})
	if m.Controlled[Home] == i {
		t.Error("insan yerde yatan oyuncuyu yönetiyor")
	}
}

func TestBananaWaitsForAFoot(t *testing.T) {
	m := crazyMatch(0, 3).playing()
	m.calm()
	m.Items = [maxItems]Item{{Kind: Banana, To: Vec{FieldW / 2, 30}, Age: 1, Flight: 1}}
	m.stepItems()
	if m.Items[0].Kind != Banana {
		t.Fatal("muz kendiliğinden kayboldu")
	}
	m.Players[3].Pos, m.Players[3].safe = Vec{FieldW / 2, 30}, 0
	if m.stepItems(); m.Players[3].Down <= 0 || m.Items[0].Kind != NoItem {
		t.Error("muza basan kaymadı")
	}
}

func TestHumanTricks(t *testing.T) {
	// Tekme: yakındaki rakip yere serilir.
	m := crazyMatch(2, 5).playing()
	m.calm()
	m.ManualSwitch = true // top uzakta: seçim ona yakın olana geçmesin
	i, j := m.Controlled[Home], m.Controlled[Away]
	m.Owner, m.passTo = -1, -1
	m.Ball = Ball{Pos: Vec{FieldW / 2, 560}}
	m.Players[i].Pos, m.Players[j].Pos = Vec{500, 300}, Vec{560, 300}
	m.Players[i].trickCD = 0 // santradan hemen sonra hile yok
	m.Step([2]Input{{Trick: true}})
	for range 15 {
		m.Step([2]Input{})
	}
	if m.Players[j].Down <= 0 {
		t.Error("tekme işe yaramadı")
	}
	// Çalım: yanındakilerin başı döner ya da atan kendi düşer.
	spun, fell := 0, 0
	for seed := range uint64(40) {
		m := crazyMatch(2, seed+1).playing()
		i, j := m.Controlled[Home], m.Controlled[Away]
		m.take(i)
		m.Players[i].trickCD = 0
		m.Players[j].Pos = m.Players[i].Pos.Add(Vec{50, 0})
		m.trick(i)
		if m.Players[i].Down > 0 {
			fell++
		} else if m.Players[j].Stun > 0 && m.Owner == i {
			spun++
		}
		if m.trick(i) {
			t.Fatal("art arda iki hile yapılabildi")
		}
	}
	if spun < 20 || fell < 3 || spun+fell != 40 {
		t.Errorf("40 çalımın %d'i tuttu, %d'inde atan düştü", spun, fell)
	}
}

func TestCrazySnapshot(t *testing.T) {
	host, guest := crazyMatch(2, 5), crazyMatch(2, 9)
	for i := range 60 * 60 {
		host.Step([2]Input{{Move: Vec{1, 0}, Trick: i%40 == 0}, {Move: Vec{-1, 0.2}}})
		b := host.AppendState(nil)
		if err := guest.LoadState(b); err != nil {
			t.Fatal(err)
		}
		for k, it := range host.Items {
			got := guest.Items[k]
			a, ah := it.At()
			b, bh := got.At()
			if got.Kind != it.Kind || a.Dist(b) > 0.01 || math.Abs(ah-bh) > 0.01 {
				t.Fatalf("%d. adımda eşya ayrıştı: %+v %+v", i, it, got)
			}
		}
		for k, r := range host.Runners {
			if got := guest.Runners[k]; got.Kind != r.Kind || got.Pos.Dist(r.Pos) > 0.01 || got.Caught != r.Caught {
				t.Fatalf("%d. adımda koşan ayrıştı", i)
			}
		}
		for k := range host.Players {
			if math.Abs(guest.Players[k].Down-host.Players[k].Down) > 0.01 {
				t.Fatalf("%d. adımda baygınlık ayrıştı", i)
			}
		}
	}
	good := host.AppendState(nil)
	at := matchBytes + 4*(matchFloats+len(host.Players)*(playerFloats+crazyPlayer)+2)
	bad := append([]byte(nil), good...)
	copy(bad[at:], []byte{0, 0, 0xc8, 0x42}) // 100 numaralı eşya yok
	if guest.LoadState(bad) == nil {
		t.Error("tanınmayan eşya kabul edildi")
	}
	if NewMatch(Normal, 2, 1).LoadState(good) == nil {
		t.Error("normal maç trol modunun görüntüsünü kabul etti")
	}
}
