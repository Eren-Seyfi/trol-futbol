package sim

import (
	"math"
	"testing"
)

// fight i ile j'yi yan yana, hakemi de onlara bakarken (ya da bakmazken) koyar.
func fight(t *testing.T, seen bool) (m *Match, i, j int) {
	t.Helper()
	m = crazyMatch(2, 5).playing()
	m.calm()
	m.ManualSwitch = true
	i, j = m.Controlled[Home], m.Controlled[Away]
	m.Owner, m.passTo = -1, -1
	m.Ball = Ball{Pos: Vec{530, 420}}
	m.Players[i].Pos, m.Players[j].Pos, m.Players[i].trickCD = Vec{500, 300}, Vec{560, 300}, 0
	m.Ref.Pos, m.Ref.Look = Vec{530, 200}, Vec{0, 1}
	if !seen {
		m.Ref.Busy = 5
	}
	return m, i, j
}

// calm tribünü ve hayvanları susturur.
func (m *Match) calm() {
	m.nextEvent, m.Ref.nextBusy = 1e6, 1e6
}

func (m *Match) run(sec float64) {
	for range int(sec / DT) {
		m.Step([2]Input{})
	}
}

func TestRefereeBooksOnlyWhatHeSees(t *testing.T) {
	for _, seen := range []bool{true, false} {
		m, i, j := fight(t, seen)
		m.Step([2]Input{{Trick: true}})
		for range 15 {
			m.Step([2]Input{})
		}
		if m.Players[j].Down <= 0 {
			t.Fatal("tekme tutmadı")
		}
		if got := m.Ref.Show > 0; got != seen {
			t.Fatalf("hakem bakıyor=%v, kart=%v", seen, got)
		}
		if !seen {
			continue
		}
		clock := m.Clock
		if m.Step([2]Input{}); m.Clock != clock {
			t.Error("kart gösterilirken saat işledi")
		}
		for m.Ref.Show > 0 {
			m.Step([2]Input{})
		}
		if m.Owner < 0 || m.Players[m.Owner].Team != Away {
			t.Error("serbest vuruş rakibe verilmedi")
		}
		if p := m.Players[i]; p.Yellow != 1 && p.Out == OnPitch {
			t.Errorf("kart işlenmedi: %+v", p)
		}
	}
}

func TestRefereeSight(t *testing.T) {
	r := Referee{Pos: Vec{500, 300}, Look: Vec{1, 0}}
	if !r.Sees(Vec{600, 320}) || r.Sees(Vec{400, 300}) || r.Sees(Vec{500 + SightFar + 1, 300}) {
		t.Error("görüş açısı yanlış")
	}
	for _, blind := range []Referee{{Pos: r.Pos, Look: r.Look, Busy: 1}, {Pos: r.Pos, Look: r.Look, Down: 1}} {
		if blind.Sees(Vec{600, 320}) {
			t.Error("bakmayan hakem gördü")
		}
	}
}

func TestSecondYellowSendsOffAndReserveComesOn(t *testing.T) {
	m, i, _ := fight(t, true)
	who, next := m.Players[i].Who, m.Bench[Home][0].Who
	m.book(i, YellowCard)
	for m.Ref.Show > 0 {
		m.Step([2]Input{})
	}
	if m.Players[i].Out != OnPitch {
		t.Fatal("ilk sarıda atıldı")
	}
	m.book(i, YellowCard)
	if m.Ref.Card != RedCard {
		t.Fatal("ikinci sarı kırmızı olmadı")
	}
	for m.Ref.Show > 0 {
		m.Step([2]Input{})
	}
	if m.Players[i].Out != Leaving || m.Owner == i {
		t.Fatal("kırmızı gören oyunda kaldı")
	}
	m.Step([2]Input{{Move: Vec{1, 0}}})
	if m.Controlled[Home] == i {
		t.Error("insan atılan oyuncuyu yönetiyor")
	}
	for k := 0; k < 60*20 && m.Players[i].Out != OnPitch; k++ {
		m.Step([2]Input{})
	}
	p := m.Players[i]
	if p.Who != next || p.Out != OnPitch || p.Yellow != 0 || m.Reserves(Home) != BenchSize-1 {
		t.Errorf("yedek girmedi: %d yerine %d, kulübe %+v", p.Who, next, m.Bench[Home])
	}
	if b := m.Bench[Home][0]; b.Who != who || !b.Used {
		t.Errorf("atılan kulübede değil: %+v", b)
	}
}

// Yedek bitince takım eksik oynar ama kalecisiyle baş başa kalmaz.
func TestTeamWithoutReserves(t *testing.T) {
	m := crazyMatch(0, 3).playing()
	m.calm()
	for k := range m.Bench[Home] {
		m.Bench[Home][k].Used = true
	}
	for s := 1; s < 5; s++ {
		m.sendOff(m.index(Home, s))
		m.run(longExile - 4)
	}
	for k := 0; k < 60*30; k++ {
		m.Step([2]Input{})
	}
	on := 0
	for s := 1; s < 5; s++ {
		if m.Players[m.index(Home, s)].Out == OnPitch {
			on++
		}
	}
	if on == 0 || on == 4 {
		t.Errorf("sahada %d oyuncu var", on)
	}
}

func TestSubstitution(t *testing.T) {
	m := NewMatch(Normal, 1, 4).playing() // normal maçta da olur
	m.ManualSwitch = true
	i := m.Controlled[Home]
	if m.Owner == i {
		if m.Step([2]Input{{Sub: true}}); m.Reserves(Home) != BenchSize {
			t.Error("top ayağındayken değişti")
		}
	}
	m.take(m.index(Away, 2))
	m.Players[i].Stamina = 0.1
	next := m.Bench[Home][0].Who
	m.Step([2]Input{{Sub: true}})
	if p := m.Players[i]; p.Who != next || p.Stamina < 0.9 || p.Pos.Dist(Home.Gate()) > 20 {
		t.Errorf("değişiklik olmadı: %+v", p)
	}
	for range 6 {
		m.take(m.index(Away, 2))
		m.Step([2]Input{{Sub: true}})
	}
	if m.Reserves(Home) != 0 {
		t.Error("yedekler bitmedi")
	}
	seen := map[int]bool{}
	for s := range 5 {
		seen[m.Players[m.index(Home, s)].Who] = true
	}
	for _, r := range m.Bench[Home] {
		seen[r.Who] = true
	}
	if len(seen) != 5+BenchSize {
		t.Errorf("aynı oyuncu iki yerde: %v", seen)
	}
}

func TestInjuredPlayerIsSubstitutedFirst(t *testing.T) {
	m := crazyMatch(2, 4).playing()
	m.calm()
	m.take(m.index(Away, 2))
	hurt := m.index(Home, 2)
	m.Players[hurt].Hurt = 9
	who := m.Players[hurt].Who
	m.Step([2]Input{{Sub: true}})
	if m.Players[hurt].Who == who || m.Players[hurt].Hurt > 0 {
		t.Error("sakat oyuncu değişmedi")
	}
}

func TestDogStealsAndScores(t *testing.T) {
	goals, rescued := 0, 0
	for seed := range uint64(30) {
		m := crazyMatch(0, seed+1).playing()
		m.calm()
		m.run(1)
		m.unleash(DogComes)
		had := false
		for range 60 * 25 {
			m.Step([2]Input{})
			if m.DogHasBall() {
				if had = true; m.Phase == GoalScored {
					goals++
					if m.LastScorer != m.Runners[DogSlot].Team {
						t.Fatal("köpeğin golü yanlış takıma yazıldı")
					}
					break
				}
			} else if had {
				rescued++
				break
			}
		}
	}
	t.Logf("30 köpekten %d'i gol attı, %d'i topu kaptırdı", goals, rescued)
	if goals < 15 || rescued < 3 {
		t.Errorf("köpek %d gol attı, %d kez durduruldu", goals, rescued)
	}
}

func TestCatCharmsPlayers(t *testing.T) {
	m := crazyMatch(0, 6).playing()
	m.calm()
	i := m.index(Home, 2)
	m.take(i)
	m.Runners[CatSlot] = Runner{Kind: StrayCat, Team: Away, Pos: m.Players[i].Pos.Add(Vec{15, 0}), life: 12}
	m.Step([2]Input{})
	if m.Players[i].Stun < 0.5 || m.Owner == i {
		t.Error("oyuncu kediyi sevmeden geçti")
	}
	m.Runners[CatSlot].life = 0
	if m.run(8); m.Runners[CatSlot].Kind != NoRunner {
		t.Error("kedi sahadan çıkmadı")
	}
}

// Koca maçlarda bütün yenilikler görülmeli, hiçbiri maçı kilitlememeli.
func TestRefereeInWholeMatches(t *testing.T) {
	yellow, red, subs, barks, meows, short, steps := 0, 0, 0, 0, 0, 0, 0
	const matches = 20
	dogs := 0
	for seed := range uint64(matches) {
		m := crazyMatch(0, seed+100)
		was := m.Phase
		for m.Phase != FullTime {
			m.Step([2]Input{})
			if steps++; steps > matches*60*60*20 {
				t.Fatal("maç bitmiyor")
			}
			if m.Phase == GoalScored && was != m.Phase && m.DogHasBall() {
				dogs++
			}
			was = m.Phase
			for _, e := range m.Events {
				switch {
				case e.Kind == EvCard && e.Power < 1:
					yellow++
				case e.Kind == EvCard:
					red++
				case e.Kind == EvSub:
					subs++
				case e.Kind == EvBark:
					barks++
				case e.Kind == EvMeow:
					meows++
				}
			}
			if m.Owner >= 0 && m.Players[m.Owner].Out != OnPitch {
				t.Fatal("atılan oyuncu topla oynuyor")
			}
			for i := range m.Players {
				if p := &m.Players[i]; p.Out != OnPitch {
					short++
				} else if p.Pos.Y > FieldH-PlayerR+0.01 || math.IsNaN(p.Pos.X) {
					t.Fatalf("oyuncu sahanın dışında: %v", p.Pos)
				}
			}
		}
	}
	t.Logf("maç başına: %.1f sarı, %.1f kırmızı, %.1f değişiklik, %.1f havlama, %.1f miyav, %.1f köpek golü; eksik oyuncu payı %%%.1f",
		float64(yellow)/matches, float64(red)/matches, float64(subs)/matches, float64(barks)/matches, float64(meows)/matches, float64(dogs)/matches, 100*float64(short)/float64(steps*10))
	if yellow < matches || red == 0 || subs == 0 || barks == 0 || meows == 0 || dogs == 0 {
		t.Error("yeniliklerden biri hiç görülmedi")
	}
	if yellow+red > 10*matches {
		t.Error("çok fazla kart var")
	}
}

func TestSideSnapshot(t *testing.T) {
	host, guest := crazyMatch(2, 5), crazyMatch(2, 9)
	for i := range 60 * 120 {
		host.Step([2]Input{{Move: Vec{1, 0.1}, Trick: i%50 == 0, Sub: i%1500 == 1499}, {Move: Vec{-1, 0.2}, Trick: i%70 == 0}})
		if err := guest.LoadState(host.AppendState(nil)); err != nil {
			t.Fatal(err)
		}
		if guest.Bench != host.Bench || guest.Ref.On != host.Ref.On || guest.Ref.Card != host.Ref.Card || guest.Ref.Pos.Dist(host.Ref.Pos) > 0.01 ||
			(guest.Ref.Busy > 0) != (host.Ref.Busy > 0) || guest.DogHasBall() != host.DogHasBall() {
			t.Fatalf("%d. adımda ayrıştı", i)
		}
		for k := range host.Players {
			a, b := &host.Players[k], &guest.Players[k]
			if a.Who != b.Who || a.Out != b.Out || a.Yellow != b.Yellow {
				t.Fatalf("%d. adımda %d. oyuncu ayrıştı", i, k)
			}
		}
	}
	good := host.AppendState(nil)
	for _, at := range []int{ballFloats + 9, ballFloats + 10, ballFloats + refFloats, matchFloats + 9, matchFloats + 10, matchFloats + 11} {
		bad := append([]byte(nil), good...)
		copy(bad[matchBytes+4*at:], []byte{0, 0, 0xc8, 0x42})
		if guest.LoadState(bad) == nil {
			t.Errorf("%d. sayıdaki bozukluk kabul edildi", at)
		}
	}
}
