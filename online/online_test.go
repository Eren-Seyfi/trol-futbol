package online

import (
	"context"
	"math"
	"testing"
	"time"

	"futbol/sim"
	"futbol/team"
)

func serve(t *testing.T, rooms int) *Server {
	t.Helper()
	s := NewServer(rooms)
	if err := s.Listen(0, true, nil); err != nil {
		t.Skip("kapı açılamıyor: ", err) // tarayıcı ve Node
	}
	t.Cleanup(s.Close)
	return s
}

type player struct {
	*Client
	t     *testing.T
	saved []Packet
}

func dial(t *testing.T, s *Server, name string) *player {
	t.Helper()
	c := team.New()
	c.Name = name
	cl, err := Dial(context.Background(), s.Addr(), c.Look())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cl.Close)
	return &player{Client: cl, t: t}
}

// wait aranan mesaj gelene kadar bekler, öncekileri atar.
func (p *player) wait(what string, ok func(Packet) bool) Packet {
	p.t.Helper()
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		list, err := p.Poll()
		p.saved = append(p.saved, list...)
		for i, m := range p.saved {
			if ok(m) {
				p.saved = p.saved[i+1:]
				return m
			}
		}
		p.saved = nil
		if err != nil {
			p.t.Fatalf("%s beklenirken: %v", what, err)
		}
	}
	p.t.Fatalf("%s gelmedi", what)
	return Packet{}
}

func kind(k string) func(Packet) bool { return func(p Packet) bool { return p.Kind == k } }

func full(p Packet) bool { return p.Kind == Inside && p.Looks[0] != nil && p.Looks[1] != nil }

// pair iki oyuncuyu aynı odada buluşturur.
func pair(t *testing.T, s *Server) (a, b *player) {
	a, b = dial(t, s, "KURAN"), dial(t, s, "GELEN")
	a.Send(Message{Kind: Create, Rules: sim.Rules{Seconds: 60}})
	id := a.wait("oda", kind(Inside)).Room
	found := b.wait("liste", func(p Packet) bool { return p.Kind == Rooms && len(p.Rooms) == 1 }).Rooms[0]
	if found.ID != id || found.Name != "KURAN" || !found.Open() {
		t.Fatalf("listede %+v", found)
	}
	b.Send(Message{Kind: Join, Room: id})
	m := b.wait("oda", full)
	if m.You != 1 || m.Looks[0].Name != "KURAN" || m.Looks[1].Name != "GELEN" {
		t.Fatalf("odada %+v", m.Message)
	}
	a.wait("rakip", full)
	return a, b
}

func (s *Server) shorten(rules sim.Rules) {
	s.mu.Lock()
	for _, r := range s.rooms {
		r.rules = rules
	}
	s.mu.Unlock()
}

func TestTwoPlayersPlayAWholeMatch(t *testing.T) {
	s := serve(t, 1)
	a, b := pair(t, s)
	s.shorten(sim.Rules{Players: 3, Halves: 2, Seconds: 1, Goals: 9})
	a.Send(Message{Kind: Ready})
	a.wait("hazır", func(p Packet) bool { return p.Kind == Inside && p.Ready[0] && !p.Ready[1] })
	b.Send(Message{Kind: Ready})

	played := func(p *player, done chan<- int) {
		m, n := sim.NewMatch(sim.Normal, 2, 1), 0
		defer func() { done <- n }()
		m.SetRules(p.wait("başlama", kind(Start)).Rules)
		if len(m.Players) != 6 {
			t.Errorf("%d oyuncu: odanın kuralları gelmedi", len(m.Players))
		}
		p.wait("maç sonu", func(k Packet) bool {
			if k.State != nil {
				n++
				if err := m.LoadState(k.State); err != nil {
					t.Error(err)
				}
			}
			return m.Phase == sim.FullTime
		})
	}
	an, bn := make(chan int, 1), make(chan int, 1)
	begin := time.Now()
	go played(a, an)
	go played(b, bn)
	x, y := <-an, <-bn
	if x != y || x < 200 {
		t.Errorf("biri %d, öbürü %d adım gördü", x, y)
	}
	if real := time.Since(begin).Seconds(); math.Abs(real-float64(x)/60) > 0.4 {
		t.Errorf("%d adım %.1f saniyede oynandı", x, real)
	}
	// İkisi de yeniden hazır olunca rövanş başlar.
	a.Send(Message{Kind: Ready})
	b.Send(Message{Kind: Ready})
	a.wait("rövanş", kind(Start))
}

func TestInputMovesYourPlayer(t *testing.T) {
	s := serve(t, 1)
	a, b := pair(t, s)
	a.Send(Message{Kind: Ready})
	b.Send(Message{Kind: Ready})
	m := sim.NewMatch(sim.Normal, 2, 1)
	var from sim.Vec
	b.wait("oyun", func(p Packet) bool {
		if p.State != nil {
			m.LoadState(p.State)
		}
		return m.Phase == sim.Playing
	})
	me := m.Controlled[sim.Away]
	from = m.Players[me].Pos
	b.Input(sim.Input{Move: sim.Vec{Y: -1}})
	b.wait("hareket", func(p Packet) bool {
		if p.State != nil {
			m.LoadState(p.State)
		}
		return m.Players[me].Pos.Y < from.Y-40
	})
}

func TestLeavingEndsTheMatch(t *testing.T) {
	s := serve(t, 1)
	a, b := pair(t, s)
	a.Send(Message{Kind: Ready})
	b.Send(Message{Kind: Ready})
	b.wait("başlama", kind(Start))
	a.Close() // uygulama birden kapandı
	m := b.wait("ayrılma", func(p Packet) bool { return p.Kind == Inside && p.Note != "" })
	if m.Looks[0] != nil || m.Looks[1] == nil || m.Ready != [2]bool{} {
		t.Errorf("oda %+v", m.Message)
	}
	// Boşalan yere başkası girip oynayabilmeli.
	c := dial(t, s, "YENİ")
	c.Send(Message{Kind: Join, Room: m.Room})
	if got := c.wait("oda", full); got.You != 0 {
		t.Errorf("boş yer %d verildi", got.You)
	}
	b.Send(Message{Kind: Leave})
	c.Send(Message{Kind: Leave})
	c.wait("boş liste", func(p Packet) bool { return p.Kind == Rooms && len(p.Rooms) == 0 })
}

func TestServerRefusesPolitely(t *testing.T) {
	s := serve(t, 1)
	pair(t, s)
	c := dial(t, s, "FAZLA")
	for _, m := range []Message{{Kind: Join, Room: 1}, {Kind: Join, Room: 99}, {Kind: Create}} {
		c.Send(m)
		if c.wait("ret", kind(Refuse)).Note == "" {
			t.Errorf("%v: neden yazmıyor", m.Kind)
		}
	}
	// Anlamsız mesajlar sunucuyu düşürmemeli.
	c.Send(Message{Kind: Ready})
	c.Send(Message{Kind: Leave})
	c.Send(Message{Kind: "uydurma"})
	c.Input(sim.Input{Move: sim.Vec{X: math.NaN()}})
	c.Send(Message{Kind: Create})
	c.wait("hâlâ ayakta", kind(Refuse))
}

func TestHostileLookIsCleaned(t *testing.T) {
	s := serve(t, 1)
	bad := team.Look{Name: "<çok uzun bir takım adı, sınırı aşıyor>", Kit: team.Kit{Main: 999}, Logo: team.Art{W: 1 << 30, H: 2}, Worn: []team.Item{99, -1}, Fans: -5, Cards: [sim.SquadSize]int{12345}}
	cl, err := Dial(context.Background(), s.Addr(), bad)
	if err != nil {
		t.Fatal(err)
	}
	p := &player{Client: cl, t: t}
	p.Send(Message{Kind: Create})
	l := p.wait("oda", kind(Inside)).Looks[0]
	if len([]rune(l.Name)) > team.MaxName || l.Kit.Main == 999 || l.Logo.W != 24 || len(l.Worn) != 0 || l.Fans < 0 || l.Cards[0] != 0 {
		t.Errorf("temizlenmedi: %+v", l)
	}
}

func TestRoomsAreFoundOnTheNetwork(t *testing.T) {
	s := serve(t, 1)
	if s.finder == nil {
		t.Skip("UDP kapıları dolu")
	}
	a := dial(t, s, "ARANAN")
	a.Send(Message{Kind: Create, Rules: sim.Rules{Seconds: 60}})
	a.wait("oda", kind(Inside))
	f, err := Find()
	if err != nil {
		t.Skip(err)
	}
	defer f.Close()
	for end := time.Now().Add(6 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		for _, r := range f.Rooms() {
			if r.Name != "ARANAN" {
				continue
			}
			c, err := Dial(context.Background(), r.Addr, team.New().Look())
			if err != nil {
				t.Fatalf("bulunan adrese (%s) bağlanılamadı: %v", r.Addr, err)
			}
			c.Close()
			return
		}
	}
	t.Error("oda bulunamadı")
}

func TestAddresses(t *testing.T) {
	for in, want := range map[string]string{
		"192.168.1.5":            "ws://192.168.1.5:7777/futbol",
		" 192.168.1.5:9000 ":     "ws://192.168.1.5:9000/futbol",
		"oyun.ornek.com":         "ws://oyun.ornek.com:7777/futbol",
		"https://ornek.com/":     "wss://ornek.com/futbol",
		"http://localhost:8080/": "ws://localhost:8080/futbol",
		"fe80::1":                "ws://[fe80::1]:7777/futbol",
		"":                       "", "ftp://x": "", "a b": "", ":99": "",
	} {
		got, err := URL(in)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%q -> %q, %v", in, got, err)
		}
	}
}

func TestInputSurvivesTheWire(t *testing.T) {
	in := sim.Input{Move: sim.Vec{X: 0.5, Y: -0.25}, Shoot: true, Pass: true, Trick: true}
	if got, ok := readInput(appendInput(nil, in)); !ok || got != in {
		t.Errorf("%+v", got)
	}
	if _, ok := readInput([]byte{1, 2}); ok {
		t.Error("kısa girdi kabul edildi")
	}
}

func TestFinderKeepsFirstAddress(t *testing.T) {
	f := &Finder{seen: map[uint64]sighting{}}
	addr := func() string { return f.seen[1].addr }
	now := time.Now()
	f.saw(reply{ID: 1}, "10.0.2.2:7777", now)
	f.saw(reply{ID: 1, Rooms: []RoomInfo{{ID: 5}}}, "10.0.2.3:7777", now.Add(time.Second))
	if addr() != "10.0.2.2:7777" || len(f.seen[1].Rooms) != 1 {
		t.Errorf("adres %s, odalar %v; ilk adres yeni odalarla kalmalıydı", addr(), f.seen[1].Rooms)
	}
	f.saw(reply{ID: 1}, "10.0.2.3:7777", now.Add(forgetAt+time.Second))
	if addr() != "10.0.2.3:7777" {
		t.Errorf("susan adres değişmedi: %s", addr())
	}
}
