package game

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

type slots = [2]ebiten.GamepadID

func TestAssign(t *testing.T) {
	for _, c := range []struct {
		ids    []ebiten.GamepadID
		humans int
		want   slots
	}{
		{nil, 1, slots{noPad, noPad}},
		{[]ebiten.GamepadID{4}, 1, slots{4, noPad}},
		{[]ebiten.GamepadID{4}, 2, slots{noPad, 4}},
		{[]ebiten.GamepadID{4, 7}, 2, slots{4, 7}},
	} {
		if got := assign(c.ids, c.humans); got != c.want {
			t.Errorf("assign(%v, %d) = %v, beklenen %v", c.ids, c.humans, got, c.want)
		}
	}
}

func TestReassignKeepsOwners(t *testing.T) {
	// 2. oyuncunun kolu koptu: 1. oyuncununki yerinde kalmalı.
	s, lost := reassign(slots{4, 7}, []ebiten.GamepadID{4}, 2)
	if !lost || s != (slots{4, noPad}) {
		t.Fatalf("kopma: %v %v", s, lost)
	}
	// Geri takılınca (yeni numarayla) boş yere oturmalı.
	s, lost = reassign(s, []ebiten.GamepadID{4, 9}, 2)
	if lost || s != (slots{4, 9}) {
		t.Fatalf("geri takma: %v %v", s, lost)
	}
	// Tek kişilik maçta ikinci kol kimseye verilmez.
	if s, _ = reassign(slots{4, noPad}, []ebiten.GamepadID{4, 9}, 1); s != (slots{4, noPad}) {
		t.Fatalf("tek kişilik: %v", s)
	}
}

func TestStick(t *testing.T) {
	if v := stick(0.1, -0.1); v.Len() != 0 {
		t.Errorf("ölü bölge çalışmıyor: %v", v)
	}
	if v := stick(1, 0); math.Abs(v.X-1) > 1e-9 {
		t.Errorf("tam eğim 1 olmalı: %v", v)
	}
	if v := stick(1, 1); v.Len() > 1+1e-9 {
		t.Errorf("çapraz daha hızlı: %v", v)
	}
	if v := stick(0.5, 0); v.X <= 0 || v.X >= 1 {
		t.Errorf("yarım eğim ara değer olmalı: %v", v)
	}
}
