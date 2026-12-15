package sim

import (
	"encoding/json"
	"testing"
)

func TestEveryItemHasStats(t *testing.T) {
	for k := Tomato; k < ItemKinds; k++ {
		if s := ItemStats[k]; s.Down <= 0 || s.Reach < 1 || s.Hurt < 0 || s.Hurt > 1 {
			t.Errorf("%d numaralı eşyanın özellikleri eksik: %+v", k, s)
		}
	}
	if r := crazyRules; r.ItemCount() != int(ItemKinds-Tomato) || ItemKinds > 64 {
		t.Errorf("%d eşya sayıldı", r.ItemCount())
	}
}

func TestOnlyChosenItemsAreThrown(t *testing.T) {
	throws := func(banned uint64) map[ItemKind]int {
		m := NewMatch(Normal, 0, 7)
		r := crazyRules
		r.Banned = banned
		m.SetRules(r)
		seen := map[ItemKind]int{}
		for range 2000 {
			m.Items = [maxItems]Item{}
			if k := m.pickItem(); k != NoItem {
				m.throw(k)
			}
			for _, it := range m.Items {
				if it.Kind != NoItem {
					seen[it.Kind]++
				}
			}
		}
		return seen
	}
	if all := throws(0); len(all) != int(ItemKinds-Tomato) {
		t.Errorf("40 çeşidin %d'i atıldı", len(all))
	}
	two := throws(AllItems &^ (1<<Anvil | 1<<Tomato))
	if len(two) != 2 || two[Anvil] < 800 || two[Tomato] < 800 {
		t.Errorf("seçilen iki eşya yerine %v", two)
	}
	if none := throws(AllItems); len(none) != 0 {
		t.Errorf("hiçbiri seçili değilken %v atıldı", none)
	}
}

// Kapatılan olay maç boyunca hiç yaşanmamalı, açık olanlar sürmeli.
func TestOnlyChosenEventsHappen(t *testing.T) {
	for _, only := range []ItemKind{NoItem, DogComes, CatComes, FansInvade, Tricks} {
		seen := map[ItemKind]bool{}
		for seed := range uint64(6) {
			m := NewMatch(Normal, 0, seed+1)
			r := crazyRules
			if r.Banned = AllPicks; only != NoItem {
				r.Banned &^= 1 << only
			}
			m.SetRules(r)
			for m.Phase != FullTime {
				m.Step([2]Input{})
				seen[DogComes] = seen[DogComes] || m.Runners[DogSlot].Kind != NoRunner
				seen[CatComes] = seen[CatComes] || m.Runners[CatSlot].Kind != NoRunner
				seen[FansInvade] = seen[FansInvade] || m.Runners[guardSlot].Kind != NoRunner
				for i := range m.Players {
					seen[Tricks] = seen[Tricks] || m.Players[i].foul || m.Players[i].dodge > 0
				}
				if m.Items != ([maxItems]Item{}) {
					t.Fatal("eşyalar kapalıyken eşya atıldı")
				}
			}
		}
		for _, k := range []ItemKind{DogComes, CatComes, FansInvade, Tricks} {
			if seen[k] != (k == only) {
				t.Errorf("yalnızca %d açıkken %d görüldü: %v", only, k, seen[k])
			}
		}
	}
}

func TestBannedItemsInRules(t *testing.T) {
	r := crazyRules
	r.Banned = ^uint64(0)
	if r.Repair(); r.Banned != AllPicks {
		t.Error("tanınmayan eşyalar temizlenmedi")
	}
	data, _ := json.Marshal(r)
	var back Rules
	if err := json.Unmarshal(data, &back); err != nil || back != r {
		t.Errorf("seçim JSON'da bozuldu: %+v %v", back, err)
	}
	r.Crazy = false
	if r.Repair(); r.Banned != 0 {
		t.Error("sakin maçta eşya seçimi kaldı")
	}
}

// Sahada aynı anda tek eşya ya da tek misafir olur; yenisi, öncekinin
// gitmesinden en az EventWait sonra gelir. Misafirler iki takımdan da çıkar.
func TestOneEventAtATime(t *testing.T) {
	from := map[RunnerKind][2]int{}
	things := 0
	for seed := range uint64(20) {
		m := NewMatch(Normal, 0, seed+1)
		m.SetRules(crazyRules)
		was, clear, sides := false, 0.0, [2]int{}
		for m.Phase != FullTime {
			m.Step([2]Input{})
			n := 0
			for _, it := range m.Items {
				if it.Kind != NoItem {
					n++
				}
			}
			for _, r := range m.Runners {
				if r.Kind != NoRunner && r.Kind != Guard { // görevli taraftarın peşindedir
					n++
				}
			}
			if n > 1 {
				t.Fatalf("aynı anda %d olay", n)
			}
			busy := m.Busy()
			if busy && !was {
				if things++; clear < EventWait-2*DT {
					t.Fatalf("yeni olay %.2f sn sonra geldi", clear)
				}
				for _, r := range m.Runners {
					if r.Kind != NoRunner && r.Kind != Guard {
						k := from[r.Kind]
						k[r.Team]++
						from[r.Kind] = k
						sides[r.Team]++
					}
				}
			}
			if clear += DT; busy {
				clear = 0
			}
			was = busy
		}
		if d := sides[0] - sides[1]; d < -1 || d > 1 {
			t.Errorf("misafirler dengesiz: %v", sides)
		}
	}
	t.Logf("maç başına %.1f olay, misafirler %v", float64(things)/20, from)
	for _, k := range []RunnerKind{Invader, StrayDog, StrayCat} {
		if from[k][Home] == 0 || from[k][Away] == 0 {
			t.Errorf("%d numaralı misafir iki takımdan da çıkmadı: %v", k, from[k])
		}
	}
}

// Misafir yalnızca rakibe zarar verir.
func TestGuestsHelpTheirTeam(t *testing.T) {
	for _, side := range []Team{Home, Away} {
		for _, kind := range []RunnerKind{Invader, StrayCat} {
			m := crazyMatch(2, 6).playing()
			m.calm()
			friend, rival := m.index(side, 2), m.index(side.Other(), 2)
			for i := range m.Players {
				m.Players[i].Pos = Vec{60, 60 + 50*float64(i)}
			}
			m.Players[friend].Pos, m.Players[rival].Pos = Vec{500, 300}, Vec{520, 300}
			m.Players[friend].safe, m.Players[rival].safe = 0, 0
			m.Owner, m.Ball = -1, Ball{Pos: Vec{800, 500}}
			slot := FanSlot
			if kind == StrayCat {
				slot = CatSlot
			}
			m.Runners[slot] = Runner{Kind: kind, Team: side, Pos: Vec{510, 300}, life: 10}
			m.crazyStep()
			if m.Players[rival].Stun <= 0 || m.Players[friend].Stun > 0 {
				t.Errorf("%d takımının %d misafiri yanlış kişiye çattı", side, kind)
			}
		}
		m := crazyMatch(2, 6).playing()
		m.Ball.Pos = Vec{FieldW / 2, FieldH / 2}
		if m.punt(side, 300); m.Ball.Vel.X*side.Dir() <= 0 {
			t.Errorf("%d tarafının taraftarı topu kendi kalesine vurdu", side)
		}
	}
}

// Seçilen bekleme süresine uyulmalı; eski kayıtta süre yoksa varsayılan geçerlidir.
func TestWaitBetweenEvents(t *testing.T) {
	count := func(wait int) (events int) {
		m := NewMatch(Normal, 0, 5)
		r := crazyRules
		r.Wait, r.Seconds = wait, 300
		m.SetRules(r)
		if wait == 0 {
			wait = EventWait
		}
		was, clear := false, 0.0
		for m.Phase != FullTime {
			m.Step([2]Input{})
			busy := m.Busy()
			if busy && !was {
				if events++; clear < float64(wait)-2*DT {
					t.Fatalf("%d sn beklenmedi: %.2f", wait, clear)
				}
			}
			if clear += DT; busy {
				clear = 0
			}
			was = busy
		}
		return events
	}
	short, normal, long := count(1), count(0), count(30)
	if short <= normal || normal <= long || long == 0 {
		t.Errorf("olay sayıları: 1 sn %d, varsayılan %d, 30 sn %d", short, normal, long)
	}
	r := Rules{Wait: 9}
	if r.Repair(); r.Wait != 0 {
		t.Error("sakin maçta bekleme süresi kaldı")
	}
}
