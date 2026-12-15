package sim

import (
	"math"
	"testing"
)

// Uzaktaki ekran, maçı yöneten bilgisayarla aynı şeyi görmeli.
func TestSnapshotCarriesTheMatch(t *testing.T) {
	host, guest := NewMatch(Normal, 2, 5), NewMatch(Normal, 2, 9)
	host.HalfLength = 20
	events := 0
	for i := range 60 * 60 {
		host.Step([2]Input{{Move: Vec{1, 0}, Shoot: i%90 < 40}, {Move: Vec{-1, 0.2}, Pass: i%50 == 0}})
		if err := guest.LoadState(host.AppendState(nil)); err != nil {
			t.Fatal(err)
		}
		if guest.Ball.Pos.Dist(host.Ball.Pos) > 0.01 || guest.Phase != host.Phase || guest.Score != host.Score ||
			guest.Owner != host.Owner || guest.Controlled != host.Controlled || len(guest.Events) != len(host.Events) {
			t.Fatalf("%d. adımda ayrıştı", i)
		}
		for k := range host.Players {
			if guest.Players[k].Pos.Dist(host.Players[k].Pos) > 0.01 {
				t.Fatalf("%d. adımda %d. oyuncu başka yerde", i, k)
			}
		}
		events += len(guest.Events)
	}
	if host.Phase != FullTime || events == 0 {
		t.Errorf("maç bitmedi ya da olay taşınmadı: %v, %d", host.Phase, events)
	}
}

func TestBadSnapshotIsRefused(t *testing.T) {
	m := NewMatch(Normal, 2, 1)
	m.Events = []Event{{EvKick, 1}}
	good := m.AppendState(nil)
	nan := append([]byte(nil), good...)
	copy(nan[matchBytes:], []byte{0, 0, 0xc0, 0x7f})
	bad := map[string][]byte{"boş": nil, "kısa": good[:50], "uzun": make([]byte, 4096), "tek": good[:len(good)-1], "NaN": nan}
	for at, v := range map[int]byte{0: 9, 1: 3, 2: 2, 3: 11, 4: 200, m.snapshotSize(): 99} {
		b := append([]byte(nil), good...)
		b[at] = v
		bad[string(rune('a'+at%26))] = b
	}
	before := m.Ball.Pos
	for name, b := range bad {
		if m.LoadState(b) == nil {
			t.Errorf("%s kabul edildi", name)
		}
	}
	if m.Ball.Pos != before || math.IsNaN(m.Ball.Pos.X) {
		t.Error("bozuk veri maçı değiştirdi")
	}
}
