package game

import (
	"testing"
	"time"

	"futbol/online"
	"futbol/sim"
	"futbol/team"
)

// until iki oyunu da kare kare işletir, koşul sağlanınca döner.
func until(t *testing.T, what string, games []*Game, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		for _, g := range games {
			g.updateNet()
		}
		if ok() {
			return
		}
	}
	for i, g := range games {
		t.Logf("%d: ekran %d, not %q, oda %+v", i, g.screen, g.net.note, g.net.inside)
	}
	t.Fatalf("olmadı: %s", what)
}

func hosted(t *testing.T) (host, guest *Game, both []*Game) {
	t.Helper()
	host, guest = newGame(), newGame()
	host.club.Name, guest.club.Name = "EV", "KONUK"
	both = []*Game{host, guest}
	t.Cleanup(func() { host.net.close(); guest.net.close() })
	host.set.Rules = sim.Rules{Players: 3, Halves: 1, Seconds: 60, Goals: 5}
	host.openOnline()
	host.createRoom()
	if host.net.host == nil {
		t.Skip("ağ yok: ", host.net.note)
	}
	until(t, "oda kurulması", both, func() bool { return host.screen == roomScreen })
	guest.openOnline()
	guest.connect(host.net.host.Addr(), online.Message{Kind: online.Join, Room: host.net.room.Room})
	until(t, "odaya girilmesi", both, func() bool { return guest.screen == roomScreen && host.net.full() })
	return host, guest, both
}

func TestOnlineMatchFromRoomToRoom(t *testing.T) {
	host, guest, both := hosted(t)
	if host.you() != sim.Home || host.sides[1].name != "KONUK" || guest.sides[0].name != "EV" {
		t.Fatalf("takımlar karıştı: %q %q", host.sides[1].name, guest.sides[0].name)
	}
	// Aynı renk formalar iki ekranda da aynı biçimde ayrılmalı.
	a, b := host.sides[1].kit, guest.sides[1].kit
	if a != b || contrast(paletteColor(a.Main), paletteColor(host.sides[0].kit.Main)) < 240 {
		t.Errorf("formalar: %+v %+v", a, b)
	}
	for _, g := range both {
		g.clickOn(roomButtons(g.ui())[roomReady])
		g.updateRoom()
	}
	until(t, "maçın başlaması", both, func() bool { return host.net.live && guest.net.live })
	for _, g := range both {
		if g.match.Rules != host.set.Rules || len(g.match.Players) != 6 {
			t.Fatalf("odanın ayarları gelmedi: %+v", g.match.Rules)
		}
	}
	if guest.you() != sim.Away || guest.screen != matchScreen {
		t.Fatalf("konuk %v, ekran %d", guest.you(), guest.screen)
	}
	until(t, "topun oyuna girmesi", both, func() bool { return guest.match.Phase == sim.Playing && host.match.Phase == sim.Playing })

	// Esc maçı durdurmaz, yalnızca menüyü açar.
	guest.escape = true
	guest.updateNetMatch(false)
	guest.escape = false
	clock := guest.match.Clock
	until(t, "maçın sürmesi", both, func() bool { return guest.match.Clock > clock+0.2 })
	if !guest.paused {
		t.Error("menü açılmadı")
	}
	// Konuk çıkınca kuran odada kalır ve haberi olur.
	guest.clickOn(guest.buttons()[panelMenu])
	guest.updateNetMatch(false)
	if guest.screen != onlineScreen || guest.net.live || guest.net.client != nil {
		t.Errorf("konuk çıkamadı: ekran %d", guest.screen)
	}
	until(t, "ayrılma haberi", both, func() bool { return host.screen == roomScreen && host.net.note != "" })
	if host.net.live || host.net.full() {
		t.Error("kuran hâlâ maçta görünüyor")
	}
}

func TestHostClosingIsNoticed(t *testing.T) {
	host, guest, both := hosted(t)
	host.openMenu()
	until(t, "kopma haberi", both, func() bool { return guest.screen == onlineScreen && guest.net.bad })
	if host.net.host != nil || host.screen != menuScreen {
		t.Error("kuranın sunucusu açık kaldı")
	}
}

func TestQueueCatchesUpSmoothly(t *testing.T) {
	g := newGame()
	g.net.room = online.Message{You: 1, Looks: [2]*team.Look{new(team.New().Look()), new(team.New().Look())}}
	g.startOnline(sim.DefaultRules)
	src := sim.NewMatch(sim.Normal, 2, 3)
	add := func(n int) {
		for range n {
			src.Step([2]sim.Input{})
			g.net.queue = append(g.net.queue, src.AppendState(nil))
		}
	}
	add(2)
	g.playQueue()
	if len(g.net.queue) != 1 {
		t.Errorf("bir karede %d adım oynadı", 2-len(g.net.queue))
	}
	add(9)
	for range 60 { // ağ düzenli, ama birikmiş adımlar var
		add(1)
		g.playQueue()
	}
	if n := len(g.net.queue); n > 4 {
		t.Errorf("gecikme kapanmadı: %d adım", n)
	}
	add(200)
	if g.playQueue(); len(g.net.queue) > 4 {
		t.Errorf("uzun kopukluktan sonra %d adım geride", len(g.net.queue))
	}
	g.net.queue = [][]byte{{1, 2, 3}}
	if g.playQueue(); g.net.live || !g.net.bad {
		t.Error("bozuk veri fark edilmedi")
	}
}

func TestAwayKitIsAlwaysDistinct(t *testing.T) {
	for a := 1; a < len(team.Palette); a++ {
		for b := 1; b < len(team.Palette); b++ {
			for c := 1; c < len(team.Palette); c++ {
				k := awayKit(team.Kit{Main: a}, team.Kit{Main: b, Trim: c})
				if d := contrast(paletteColor(a), paletteColor(k.Main)); d < 240 {
					t.Fatalf("%d renge karşı %d/%d: %+v, fark %d", a, b, c, k, d)
				}
			}
		}
	}
}

func TestAddressIsTyped(t *testing.T) {
	g := newGame()
	g.net.server = true
	g.screen = addressScreen
	press := func(label string) {
		for _, b := range addressButtons() {
			if b.label == label {
				g.clickOn(b)
				g.updateAddress()
				return
			}
		}
		t.Fatalf("%q tuşu yok", label)
	}
	for _, k := range "10.0.0.x" {
		press(string(k))
	}
	press("Sil")
	press("5")
	press("Tamam")
	defer g.net.close()
	if g.set.Server != "10.0.0.5" || g.screen != onlineScreen || g.net.dialing == nil {
		t.Errorf("adres %q, ekran %d", g.set.Server, g.screen)
	}
}

// Taraftarlar tezahüratta aynı anda aynı hareketi yapmamalı, ama davulcular
// çaldıkları sesten kopmamalı.
func TestFansMoveOnTheirOwn(t *testing.T) {
	g := newGame()
	g.startMatch()
	g.match.Phase = sim.Playing
	w := &g.crowd
	w.start(g, sim.Home, true)
	for _, sec := range []float64{2.1, 3.6, 4.9} {
		w.chant = int(sec * 60)
		poses, still := map[pose]int{}, 0
		for seat := range 300 {
			_, lift, p := w.act(g, sim.Home, int(hash(seat, 1)), seat%12 == 0)
			poses[p]++
			if lift < 0.5 {
				still++
			}
		}
		for p, n := range poses {
			if n > 200 {
				t.Errorf("%.1f sn: 300 kişinin %d'i aynı duruşta (%d)", sec, n, p)
			}
		}
		if len(poses) < 4 || still < 30 {
			t.Errorf("%.1f sn: %d çeşit duruş, %d kişi sakin", sec, len(poses), still)
		}
	}
	hits, last := 0, pose(-1)
	for w.chant = 1; w.chant < 7*60; w.chant++ {
		if _, p := w.drumming(g, sim.Home, 0, kindDrum); p != last {
			hits, last = hits+1, p
		}
	}
	if hits != 20 { // 4 kalıp x 5 vuruş
		t.Errorf("davulcu %d kez vurdu, 20 olmalı", hits)
	}
}
