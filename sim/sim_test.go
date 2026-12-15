package sim

import (
	"math"
	"testing"
)

// step tek insanlı maçlarda yalnızca Home girdisini verir.
func step(m *Match, in Input) { m.Step([2]Input{Home: in}) }

func playing(t *testing.T) *Match {
	t.Helper()
	m := NewMatch(Normal, 1, 1)
	for m.Phase == Kickoff {
		step(m, Input{})
	}
	return m
}

// clearAway sahayı belirli oyuncular dışında köşeye toplar.
func clearAway(m *Match, keep ...int) {
next:
	for i := range m.Players {
		for _, k := range keep {
			if i == k {
				continue next
			}
		}
		m.Players[i].Pos = Vec{60 + float64(i)*30, 570}
	}
}

func TestBallSlowsAndStops(t *testing.T) {
	b := Ball{Pos: Vec{300, 300}, Vel: Vec{200, 0}}
	for range 600 {
		b.step(DT)
	}
	if b.Vel != (Vec{}) {
		t.Fatalf("top durmadı: %v", b.Vel)
	}
}

func TestBallBouncesOffWalls(t *testing.T) {
	for _, b := range []Ball{
		{Pos: Vec{500, 20}, Vel: Vec{0, -5000}}, {Pos: Vec{500, 580}, Vel: Vec{0, 5000}},
		{Pos: Vec{20, 100}, Vel: Vec{-5000, 0}}, {Pos: Vec{1100, 100}, Vel: Vec{5000, 0}},
	} {
		v := b.Vel
		for range 60 {
			if _, goal := b.step(DT); goal {
				t.Fatalf("duvara giden top gol sayıldı: %v", v)
			}
			if b.Pos.X < 0 || b.Pos.X > FieldW || b.Pos.Y < 0 || b.Pos.Y > FieldH {
				t.Fatalf("top sahadan çıktı: %v", b.Pos)
			}
		}
	}
}

func TestPostStopsFastBall(t *testing.T) {
	b := Ball{Pos: Vec{900, GoalTop}, Vel: Vec{shotMax, 0}}
	for range 60 {
		if _, goal := b.step(DT); goal {
			t.Fatal("top direğin içinden geçti")
		}
	}
	if b.Vel.X >= 0 {
		t.Fatalf("top direkten geri sekmedi: %v", b.Vel)
	}
}

func TestGoalThenConcedingTeamKicksOff(t *testing.T) {
	m := playing(t)
	clearAway(m)
	m.Owner = -1
	m.Ball = Ball{Pos: Vec{FieldW - 30, FieldH / 2}, Vel: Vec{900, 0}}
	for range 5 {
		step(m, Input{})
	}
	if m.Score != [2]int{1, 0} || m.Phase != GoalScored {
		t.Fatalf("skor %v evre %v", m.Score, m.Phase)
	}
	for m.Phase == GoalScored {
		step(m, Input{})
	}
	if m.Phase != Kickoff || m.Players[m.Owner].Team != Away {
		t.Fatal("santrayı golü yiyen takım yapmalı")
	}
	if m.Score != [2]int{1, 0} {
		t.Fatalf("gol iki kez sayıldı: %v", m.Score)
	}
}

func shotSpeed(t *testing.T, frames int) float64 {
	m := playing(t)
	clearAway(m, m.Controlled[Home])
	for range frames {
		step(m, Input{Shoot: true})
	}
	step(m, Input{})
	if m.Owner != -1 {
		t.Fatal("şut çekilmedi")
	}
	return m.Ball.Vel.Len()
}

func TestLongerChargeShootsHarder(t *testing.T) {
	weak, strong := shotSpeed(t, 2), shotSpeed(t, 60)
	if strong < weak+300 || strong > shotMax {
		t.Fatalf("zayıf %v güçlü %v", weak, strong)
	}
}

func TestPassReachesTeammate(t *testing.T) {
	m := playing(t)
	from := m.Controlled[Home]
	to := m.index(Home, 2)
	clearAway(m, from, to)
	m.Players[to].Pos = m.Players[from].Pos.Add(Vec{250, -100})
	step(m, Input{Pass: true, Move: Vec{1, -0.4}})
	if m.Owner != -1 {
		t.Fatal("pas çıkmadı")
	}
	for range 120 {
		step(m, Input{})
		if m.Owner == to {
			if m.Controlled[Home] != to {
				t.Fatal("kontrol alıcıya geçmeli")
			}
			return
		}
	}
	t.Fatalf("pas ulaşmadı, sahip %d top %v", m.Owner, m.Ball)
}

func TestKickWithoutDirectionIsFinite(t *testing.T) {
	m := playing(t)
	m.kick(m.Controlled[Home], Vec{}, 500)
	if v := m.Ball.Vel.Len(); math.IsNaN(v) || math.Abs(v-500) > 1 {
		t.Fatalf("hız %v", v)
	}
}

func TestTackleStealsAndResetsCharge(t *testing.T) {
	m := playing(t)
	thief := m.index(Away, 1)
	clearAway(m, m.Controlled[Home], thief)
	for range 10 {
		step(m, Input{Shoot: true})
	}
	if m.Charge[Home] == 0 {
		t.Fatal("şut şarj olmadı")
	}
	p := &m.Players[thief]
	p.Pos, p.tackleCD, p.Stun, p.Lunge = m.Ball.Pos.Add(Vec{32, 0}), 0, 0, 0
	p.startLunge(Vec{-1, 0})
	step(m, Input{Shoot: true})
	if m.Owner != thief || m.Charge[Home] != 0 {
		t.Fatalf("sahip %d, şarj %v", m.Owner, m.Charge[Home])
	}
}

func TestHumanTackle(t *testing.T) {
	m := playing(t)
	victim := m.index(Away, 4)
	clearAway(m, m.Controlled[Home], victim)
	v := &m.Players[victim]
	v.Pos, v.Facing, v.think = Vec{600, 300}, Vec{-1, 0}, 5
	m.Ball = Ball{Pos: Vec{576, 300}}
	m.Owner = victim
	m.Players[m.Controlled[Home]].Pos = Vec{530, 300}
	for range 12 {
		step(m, Input{Shoot: true})
	}
	if m.Owner != m.Controlled[Home] {
		t.Fatalf("top kapılamadı, sahip %d", m.Owner)
	}
}

func TestDiagonalIsNotFaster(t *testing.T) {
	speed := func(dir Vec) float64 {
		m := playing(t)
		clearAway(m, m.Controlled[Home])
		for range 30 {
			step(m, Input{Move: dir})
		}
		return m.Players[m.Controlled[Home]].Vel.Len()
	}
	if a, b := speed(Vec{1, 0}), speed(Vec{1, 1}); math.Abs(a-b) > 1 {
		t.Fatalf("düz %v çapraz %v", a, b)
	}
}

func TestSprintUsesStamina(t *testing.T) {
	p := Player{talent: NeutralLineup().Sheets[0].talent(), Facing: Vec{1, 0}, Stamina: 1, speedMul: 1, sprint: true, want: Vec{1, 0}, Pos: Vec{100, 100}}
	for range 60 {
		p.move(DT, false)
	}
	if p.Stamina > 0.75 || p.Vel.Len() < runSpeed+10 {
		t.Fatalf("enerji %v hız %v", p.Stamina, p.Vel.Len())
	}
	p.want = Vec{}
	before := p.Stamina
	for range 60 {
		p.move(DT, false)
	}
	if p.Stamina <= before {
		t.Fatal("enerji dolmadı")
	}
}

// playOut maçı sonuna kadar oynatır ve her karede değişmezleri denetler.
func playOut(t *testing.T, m *Match, input func(*Match) Input) {
	t.Helper()
	halftime := false
	for range 60 * 60 * 10 {
		step(m, input(m))
		halftime = halftime || m.Phase == HalfTime
		for i, p := range m.Players {
			if !(p.Pos.X >= 0 && p.Pos.X <= FieldW && p.Pos.Y >= 0 && p.Pos.Y <= FieldH) {
				t.Fatalf("oyuncu %d saha dışında: %v", i, p.Pos)
			}
		}
		if b := m.Ball.Pos; !(b.X >= -GoalDepth && b.X <= FieldW+GoalDepth && b.Y >= 0 && b.Y <= FieldH) {
			t.Fatalf("top saha dışında: %v", b)
		}
		if m.Phase == FullTime {
			if !m.decided() && (halftime != (m.Rules.Halves > 1) || m.Half != m.Rules.Halves) {
				t.Fatal("devre arası atlandı")
			}
			return
		}
	}
	t.Fatal("maç bitmedi")
}

func TestFullMatches(t *testing.T) {
	for humans := range 3 {
		for d := Easy; d <= Hard; d++ {
			var total [2]int
			for seed := range uint64(30) {
				m := NewMatch(d, humans, seed)
				playOut(t, m, func(*Match) Input { return Input{} })
				total[0] += m.Score[0]
				total[1] += m.Score[1]
			}
			t.Logf("insan=%d zorluk=%d: 30 maçta toplam %v", humans, d, total)
			if humans == 0 && total[0]+total[1] < 15 {
				t.Errorf("zorluk %d: neredeyse hiç gol yok: %v", d, total)
			}
			if humans == 0 && d == Easy && total[0] <= total[1] {
				t.Errorf("kolay rakip Normal takımdan güçlü: %v", total)
			}
			if humans == 0 && d == Hard && total[1] <= total[0] {
				t.Errorf("zor rakip Normal takımdan zayıf: %v", total)
			}
		}
	}
}

// Rastgele tuşlara basan bir insan da oyunu bozamamalı.
func TestRandomInput(t *testing.T) {
	for seed := range uint64(20) {
		m := NewMatch(Hard, 1, seed)
		playOut(t, m, func(m *Match) Input {
			r := m.rng
			return Input{
				Move:   Vec{float64(r.IntN(3) - 1), float64(r.IntN(3) - 1)},
				Sprint: r.IntN(2) == 0, Shoot: r.IntN(3) > 0, Pass: r.IntN(40) == 0,
			}
		})
	}
}

func TestKickoffGrace(t *testing.T) {
	for seed := range uint64(30) {
		m := NewMatch(Hard, 1, seed)
		for range int((kickoffWait + 1) / DT) {
			step(m, Input{})
		}
		if m.Owner != m.front(Home) {
			t.Fatalf("santradan hemen sonra top kapıldı (tohum %d)", seed)
		}
	}
}

// Basit ama aktif oynayan biri gol atabilmeli; zorluk arttıkça zorlanmalı.
func TestSimpleHumanCanPlay(t *testing.T) {
	for d := Easy; d <= Hard; d++ {
		var f, a, wins int
		for seed := range uint64(30) {
			m := NewMatch(d, 1, seed)
			playOut(t, m, func(m *Match) Input { return simpleHuman(m, Home) })
			f, a = f+m.Score[0], a+m.Score[1]
			if m.Score[0] > m.Score[1] {
				wins++
			}
		}
		t.Logf("zorluk=%d: 30 maçta %d galibiyet, gol %d-%d", d, wins, f, a)
		if f == 0 {
			t.Errorf("zorluk %d: insan hiç gol atamıyor", d)
		}
		if d == Easy && wins < 15 {
			t.Errorf("kolay seviye fazla zor: %d galibiyet", wins)
		}
	}
}

func simpleHuman(m *Match, t Team) Input {
	if m.Phase != Playing {
		return Input{}
	}
	flip := func(v Vec) Vec { // t hangi yöne hücum ederse etsin sağa çevir
		return Vec{v.X * t.Dir(), v.Y}
	}
	p := &m.Players[m.Controlled[t]]
	if m.Owner != m.Controlled[t] {
		to := m.Ball.Pos.Sub(p.Pos)
		return Input{Move: flip(to.Norm()), Sprint: to.Len() > 80, Shoot: to.Len() < 50 && m.rng.IntN(15) == 0}
	}
	to := t.TargetGoal().Add(Vec{0, 55}).Sub(p.Pos)
	return Input{
		Move: flip(to.Norm()), Sprint: true,
		Shoot: to.Len() < 380 && m.Charge[t] < 0.7,
		Pass:  to.Len() > 380 && m.pressure(p) < 60 && m.rng.IntN(15) == 0,
	}
}

// Her düdük bir kez çalmalı, gol olayları skorla birebir tutmalı.
func TestEventsMatchWhatHappened(t *testing.T) {
	for seed := range uint64(10) {
		m := NewMatch(Normal, 0, seed)
		count := map[EventKind]int{}
		for m.Phase != FullTime {
			step(m, Input{})
			for _, e := range m.Events {
				count[e.Kind]++
				if e.Power < 0 || e.Power > 1 {
					t.Fatalf("sertlik aralık dışı: %+v", e)
				}
			}
		}
		if count[EvHalfWhistle] != 1 || count[EvFullWhistle] != 1 {
			t.Fatalf("düdük sayısı yanlış: %v", count)
		}
		if count[EvGoal] != m.Score[0]+m.Score[1] {
			t.Fatalf("gol olayı %d, skor %v", count[EvGoal], m.Score)
		}
		if count[EvKick] == 0 || count[EvSave] == 0 || count[EvSteal] == 0 {
			t.Fatalf("eksik olaylar: %v", count)
		}
		if step(m, Input{}); len(m.Events) != 0 {
			t.Fatal("maç sonu düdüğü tekrarlanıyor")
		}
	}
}

func TestPostHitIsReported(t *testing.T) {
	m := playing(t)
	clearAway(m)
	m.Owner = -1
	m.Ball = Ball{Pos: Vec{FieldW - 40, GoalTop}, Vel: Vec{900, 0}}
	for range 10 {
		step(m, Input{})
		for _, e := range m.Events {
			if e.Kind == EvPost {
				return
			}
		}
	}
	t.Fatal("direk olayı gelmedi")
}

// mirror sahayı yatayda çevirir: Away, Home'un ayna görüntüsüdür.
func mirror(in Input) Input { in.Move.X = -in.Move.X; return in }

func TestSecondPlayerControlsAway(t *testing.T) {
	m := NewMatch(Normal, 2, 1)
	for m.Phase == Kickoff {
		step(m, Input{})
	}
	me := m.index(Away, 2)
	clearAway(m, me)
	p := &m.Players[me]
	p.Pos, p.Facing = Vec{500, 300}, Vec{-1, 0}
	m.Ball, m.Owner = Ball{Pos: Vec{476, 300}}, me
	for range 20 {
		m.Step([2]Input{Away: {Shoot: true}})
	}
	if m.Controlled[Away] != me || m.Charge[Away] == 0 || m.Charge[Home] != 0 {
		t.Fatalf("kontrol %v şarj %v", m.Controlled, m.Charge)
	}
	m.Step([2]Input{})
	if m.Owner != -1 || m.Ball.Vel.X >= 0 {
		t.Fatalf("2. oyuncu sola şut çekmeliydi: sahip %d top %v", m.Owner, m.Ball.Vel)
	}
}

// Rakibin tuşa basması benim şut gücümü sıfırlamamalı.
func TestChargeIsPerPlayer(t *testing.T) {
	m := NewMatch(Normal, 2, 1)
	for m.Phase == Kickoff {
		step(m, Input{})
	}
	clearAway(m, m.Controlled[Home])
	for range 20 {
		m.Step([2]Input{{Shoot: true}, {Pass: true, Move: Vec{0, 1}}})
	}
	if m.Charge[Home] < 0.3 {
		t.Fatalf("şut gücü kayboldu: %v", m.Charge)
	}
}

// Aynı oynayan iki insandan hiçbiri taraf avantajı görmemeli.
func TestTwoPlayerIsFair(t *testing.T) {
	var goals [2]int
	const matches = 120
	for seed := range uint64(matches) {
		m := NewMatch(Normal, 2, seed)
		for m.Phase != FullTime {
			m.Step([2]Input{simpleHuman(m, Home), mirror(simpleHuman(m, Away))})
		}
		goals[0] += m.Score[0]
		goals[1] += m.Score[1]
	}
	t.Logf("%d maçta gol %v", matches, goals)
	if r := float64(goals[0]) / float64(goals[1]); r < 0.75 || r > 1.33 {
		t.Errorf("taraf avantajı var: %v", goals)
	}
}

func TestManualSwitchKeepsPlayer(t *testing.T) {
	for _, manual := range []bool{false, true} {
		m := NewMatch(Normal, 1, 1)
		m.ManualSwitch = manual
		m.Phase, m.Owner, m.passTo = Playing, -1, -1
		m.Controlled[Home] = 4
		m.Players[4].Pos, m.Players[1].Pos = Vec{900, 100}, Vec{200, 300}
		m.Ball = Ball{Pos: Vec{220, 300}}
		m.updateControl(Home)
		if got := m.Controlled[Home] == 4; got != manual {
			t.Errorf("elle=%v: yönetilen oyuncu %d", manual, m.Controlled[Home])
		}
	}
}
