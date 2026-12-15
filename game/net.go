package game

import (
	"context"
	"errors"
	"image/color"
	"math"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"

	"futbol/online"
	"futbol/sim"
	"futbol/team"
)

// netView online oyunun durumudur: bağlantı, odalar ve süren maç.
type netView struct {
	server  bool // Sunucu sekmesi açık; değilse Yerel ağ
	focus   int
	page    int
	note    string
	bad     bool
	address []rune // adres ekranında yazılan

	finder  *online.Finder // yerel ağdaki odaları arar
	host    *online.Server // odayı bu cihaz kurduysa
	client  *online.Client
	dialing chan dialed // bağlanma sürüyorsa
	cancel  context.CancelFunc
	next    online.Message // bağlanınca gönderilecek istek; boşsa yalnızca bağlan

	rooms  []online.RoomInfo // sunucudaki odalar
	inside bool
	left   bool           // çıkış istendi; yoldaki eski oda mesajları sayılmaz
	room   online.Message // içinde bulunulan oda

	live  bool     // maç ekranda (bitmiş olsa da)
	queue [][]byte // henüz oynatılmamış adımlar
	late  int      // kuyruk kaç karedir gereğinden uzun
}

type dialed struct {
	client *online.Client
	err    error
}

const inBrowser = runtime.GOOS == "js"

var errNoLAN = errors.New("Tarayıcı yerel ağa erişemez: Sunucu sekmesini kullan")

// you ekran başındaki oyuncunun takımıdır; yerel maçlarda hep soldaki.
func (g *Game) you() sim.Team {
	if g.net.live {
		return sim.Team(g.net.room.You)
	}
	return sim.Home
}

func (n *netView) say(note string, bad bool) { n.note, n.bad = note, bad }

// hangUp bağlantıyı ve varsa bu cihazdaki sunucuyu kapatır.
func (n *netView) hangUp() {
	if n.dialing != nil {
		n.cancel()
		go func(ch chan dialed) { // tam o anda bağlandıysa açık kalmasın
			if d := <-ch; d.client != nil {
				d.client.Close()
			}
		}(n.dialing)
		n.dialing = nil
	}
	if n.client != nil {
		n.client.Close()
		n.client = nil
	}
	if n.host != nil {
		n.host.Close()
		n.host = nil
	}
	n.rooms, n.inside, n.left, n.live, n.queue, n.page = nil, false, false, false, nil, 0
}

func (n *netView) close() {
	n.hangUp()
	if n.finder != nil {
		n.finder.Close()
		n.finder = nil
	}
}

func (g *Game) openOnline() {
	g.net.close()
	g.net = netView{server: g.net.server || inBrowser, focus: netCreate}
	g.showRooms()
}

// showRooms seçili sekmenin oda listesini açar ve tazelemeye başlar.
func (g *Game) showRooms() {
	n := &g.net
	g.screen, g.paused, g.humans = onlineScreen, false, 0
	if n.server {
		if n.finder != nil {
			n.finder.Close()
			n.finder = nil
		}
		if n.client == nil && n.dialing == nil {
			if addr := g.serverAddr(); addr != "" {
				g.connect(addr, online.Message{})
			}
		}
		return
	}
	n.hangUp()
	if inBrowser {
		n.say(errNoLAN.Error(), true)
	} else if n.finder == nil {
		var err error
		if n.finder, err = online.Find(); err != nil {
			n.say("Ağ aranamıyor: odaya adresiyle bağlan", true)
		}
	}
}

// serverAddr kayıtlı sunucudur; web sürümünde yoksa sayfayı veren sunucu.
func (g *Game) serverAddr() string {
	if g.set.Server != "" {
		return g.set.Server
	}
	return pageHost()
}

func (g *Game) connect(addr string, next online.Message) {
	n := &g.net
	n.hangUp()
	ctx, cancel := context.WithCancel(context.Background())
	ch, look := make(chan dialed, 1), g.club.Look()
	go func() {
		c, err := online.Dial(ctx, addr, look)
		ch <- dialed{c, err}
	}()
	n.dialing, n.cancel, n.next = ch, cancel, next
	n.say("Bağlanıyor: "+addr, false)
}

// canCreate oda kurulabileceğini söyler; kurulamıyorsa nedenini ekrana yazar.
func (n *netView) canCreate() bool {
	switch {
	case n.server && n.client == nil:
		n.say("Önce bir sunucuya bağlan", true)
		return false
	case !n.server && inBrowser:
		n.say(errNoLAN.Error(), true)
		return false
	}
	return true
}

// createRoom seçili maç ayarlarıyla oda kurar: yerel ağda bu cihaz sunucu olur.
func (g *Game) createRoom() {
	n := &g.net
	if !n.canCreate() {
		return
	}
	ask := online.Message{Kind: online.Create, Rules: g.set.Rules}
	if n.server {
		n.client.Send(ask)
		return
	}
	host := online.NewServer(1)
	if err := host.Listen(online.Port, false, nil); err != nil {
		n.say("Oda açılamadı: ağ kullanılamıyor", true)
		return
	}
	g.connect(host.Addr(), ask)
	n.host = host
	n.say("", false)
}

// leaveRoom odadan çıkıp listeye döner.
func (g *Game) leaveRoom() {
	n := &g.net
	if n.client != nil {
		n.client.Send(online.Message{Kind: online.Leave})
		n.left = true
	}
	n.inside, n.live, n.queue = false, false, nil
	n.say("", false)
	g.endMatch()
	g.showRooms()
}

// endMatch ekrandaki maçı bırakıp arka plana yeni bir gösteri maçı koyar.
func (g *Game) endMatch() {
	g.crowd.stop(g)
	g.match = sim.NewMatch(sim.Normal, 0, uint64(g.ticks)+1)
	g.dress()
	g.paused, g.humans, g.confetti, g.prevPhase = false, 0, nil, sim.Kickoff
}

// dropped kopan bağlantının ardından listeye döner.
func (g *Game) dropped(err error) {
	n := &g.net
	was, why := n.inside, ""
	if n.bad { // sunucu kapatmadan önce nedenini söyledi
		why = n.note
	}
	n.hangUp()
	if was {
		g.endMatch()
	}
	if n.server {
		g.screen = onlineScreen // kendiliğinden yeniden bağlanmaz: sunucu kapalı olabilir
	} else {
		g.showRooms()
	}
	if n.say(err.Error(), true); why != "" {
		n.note = why
	}
}

// updateNet ağdan gelenleri her karede, hangi ekran açık olursa olsun işler.
func (g *Game) updateNet() {
	n := &g.net
	if n.dialing != nil {
		select {
		case d := <-n.dialing:
			n.dialing = nil
			if d.err != nil {
				g.dropped(d.err)
				return
			}
			n.client = d.client
			n.say("", false)
			if n.next.Kind != "" {
				n.client.Send(n.next)
			}
		default:
		}
	}
	if n.client == nil {
		return
	}
	list, err := n.client.Poll()
	for _, p := range list {
		if p.State != nil {
			if n.live {
				n.queue = append(n.queue, p.State)
			}
			continue
		}
		if g.hear(p.Message); n.client == nil {
			return
		}
	}
	if err != nil {
		g.dropped(err)
		return
	}
	if n.live {
		g.playQueue()
	}
}

// hear sunucunun bir mesajını işler.
func (g *Game) hear(m online.Message) {
	n := &g.net
	switch m.Kind {
	case online.Rooms: // yalnızca oda dışındayken gelir
		n.rooms, n.left = m.Rooms, false
	case online.Refuse:
		n.say(m.Note, true)
		if !n.server && !n.inside { // yerel odaya girilemedi: aramaya dön
			n.hangUp()
		}
	case online.Inside:
		mine := m.You == 0 || m.You == 1
		if n.left || !mine || m.Looks[m.You] == nil {
			return
		}
		gone := m.Looks[1-m.You] == nil
		n.inside, n.room = true, m
		if n.live && !gone { // maç bitti, sonuç ekranda duruyor
			return
		}
		if n.live {
			n.live, n.queue = false, nil
			g.endMatch()
		}
		g.screen, n.focus = roomScreen, roomReady
		n.say(m.Note, gone && m.Note != "")
		g.dressRoom()
	case online.Start:
		if n.inside && n.full() {
			g.startOnline(m.Rules)
		}
	}
}

// dressRoom tribünü ve formaları odadaki takımlara göre giydirir.
func (g *Game) dressRoom() {
	for t, l := range g.net.room.Looks {
		if l == nil {
			continue
		}
		s := side{name: l.Name, kit: l.Kit, logo: artImage(l.Logo), flag: artImage(l.Flag), gear: worn(l.Worn), fill: fullness(l.Fans)}
		for i, id := range l.Cards {
			s.cards[i], _ = team.Find(id)
		}
		g.sides[t] = s
	}
	if l := g.net.room.Looks; l[0] != nil && l[1] != nil {
		g.sides[1].kit = awayKit(l[0].Kit, l[1].Kit)
	}
}

// awayKit iki forma birbirine karışıyorsa deplasman takımına yedek forma
// verir. İki ekranda da aynı sonucu vermelidir.
func awayKit(home, away team.Kit) team.Kit {
	apart := func(k team.Kit) int { return contrast(paletteColor(home.Main), paletteColor(k.Main)) }
	if apart(away) >= 240 {
		return away
	}
	spare := away
	spare.Main, spare.Trim = away.Trim, away.Main
	if apart(spare) >= 240 {
		return spare
	}
	spare.Main, spare.Trim = 1, 16 // beyaz, siyah
	if white := apart(spare); white < 240 {
		spare.Main, spare.Trim = 16, 1
	}
	return spare
}

func (g *Game) startOnline(rules sim.Rules) {
	n := &g.net
	g.screen, g.paused, g.humans = matchScreen, false, 1
	n.live, n.queue, n.late = true, nil, 0
	g.match = sim.NewMatch(sim.Normal, 2, 1)
	g.match.SetRules(rules)
	g.match.Enter() // ilk görüntü gelene kadar da saha boş görünsün
	g.dressRoom()
	g.crowd.stop(g)
	g.resultAge, g.waitShoot = 0, [2]bool{true, true}
	g.pads.slots = assign(g.pads.ids, 1)
	g.confetti, g.prevPhase, g.crazy, g.goals = nil, sim.Kickoff, craziness{}, nil
}

// playQueue gelen adımları ekrana taşır. Her karede bir adım oynatılır; ağ
// takılıp birden çok adım birikirse fark yavaşça kapatılır ki sıçrama olmasın.
func (g *Game) playQueue() {
	n := &g.net
	steps := min(1, len(n.queue))
	const calm, far = 3, 30
	if n.late++; len(n.queue) <= calm {
		n.late = 0
	}
	switch {
	case len(n.queue) > far: // uzun kopukluk: bugüne atla
		steps = len(n.queue) - calm
	case n.late > 20:
		steps = 2
	}
	for _, state := range n.queue[:steps] {
		if err := g.match.LoadState(state); err != nil {
			g.dropped(online.ErrGone)
			return
		}
		g.settle()
	}
	n.queue = n.queue[steps:]
	if g.match.Phase == sim.FullTime {
		g.updateConfetti()
		g.resultAge++
	}
}

// updateNetMatch online maçın girdisidir. Maç karşı tarafta da sürdüğü için
// duraklatılamaz; Esc yalnızca menüyü açar.
func (g *Game) updateNetMatch(padLost bool) {
	n := &g.net
	if g.match.Phase == sim.FullTime {
		g.paused = false
		if !g.resultReady() {
			return
		}
		choice := g.mouse.clicked(g.buttons())
		switch {
		case choice == panelMain || pressed(ebiten.KeyEnter) || g.pads.pressed(padPass, padStart):
			if !n.room.Ready[n.room.You] {
				n.client.Send(online.Message{Kind: online.Ready})
				g.sound.blipAccept()
			}
		case choice == panelMenu || g.escape || pressed(ebiten.KeyM) || g.pads.pressed(padBack):
			g.leaveRoom()
		}
		return
	}
	toggle := g.escape || g.touch.fresh[touchPause] || g.pads.pressed(padStart)
	if g.paused {
		choice := g.mouse.clicked(g.buttons())
		switch {
		case choice == panelMain || toggle || pressed(ebiten.KeyEnter) || g.pads.pressed(padPass):
			g.paused, g.waitShoot = false, [2]bool{true, true}
		case choice == panelMenu || pressed(ebiten.KeyM) || g.pads.pressed(padBack):
			g.leaveRoom()
			return
		}
	} else if toggle || padLost {
		g.paused, g.padLost = true, false
	}
	in := sim.Input{}
	if !g.paused && ebiten.IsFocused() {
		in = g.readInputs()[0]
	}
	if n.client != nil {
		n.client.Input(in)
	}
}

// rematchNote maç sonunda rövanşın durumudur.
func (g *Game) rematchNote() string {
	r := g.net.room
	switch {
	case r.Ready[r.You]:
		return "Rakibin de rövanş istemesi bekleniyor"
	case r.Ready[1-r.You]:
		return "Rakip rövanş istiyor!"
	}
	return ""
}

func (g *Game) netPanelButtons() []button {
	main := sign{iconPlay, "Devam (Enter)"}
	if g.match.Phase == sim.FullTime {
		main = sign{iconAgain, "Rövanş (Enter)"}
	}
	list := panelButtons(main, g.ui())
	list[panelMenu].icon, list[panelMenu].label = iconLeave, "Odadan çık (M)"
	return list
}

// --- Oda listesi ---

const (
	netLAN = iota
	netServer
	netCreate
	netAddress
	netBack
	netPrev
	netNext
	netRows // buradan sonrası odalar
)

const netPerPage = 5

// entry listede görünen bir odadır; addr boşsa bağlı olunan sunucudadır.
type entry struct {
	online.RoomInfo
	addr string
}

func (n *netView) entries() (list []entry) {
	if n.server {
		for _, r := range n.rooms {
			list = append(list, entry{r, ""})
		}
	} else if n.finder != nil {
		for _, r := range n.finder.Rooms() {
			list = append(list, entry{r.RoomInfo, r.Addr})
		}
	}
	return list
}

func (n *netView) visible() []entry {
	list := n.entries()
	n.page = min(n.page, max(0, (len(list)-1)/netPerPage))
	list = list[n.page*netPerPage:]
	return list[:min(len(list), netPerPage)]
}

func (g *Game) onlineButtons() []button {
	const x, w = 880, 360
	h := min(88, g.ui().size(64, 80))
	addr := "Adresle bağlan"
	if g.net.server {
		addr = "Sunucu adresi"
	}
	list := []button{
		netLAN:     {40, 92, 400, 72, iconWifi, "Yerel ağ"},
		netServer:  {450, 92, 400, 72, iconGlobe, "Sunucu"},
		netCreate:  {x, 180, w, h, iconPlus, "Oda kur"},
		netAddress: {x, 280, w, h, iconKeys, addr},
		netBack:    {x, 590, w, h, iconBack, "Ana menü"},
		netPrev:    {x, 490, w/2 - 6, 72, iconBack, ""},
		netNext:    {x + w/2 + 6, 490, w/2 - 6, 72, iconNext, ""},
	}
	for i := range g.net.visible() {
		list = append(list, button{x: 40, y: 180 + float64(i)*98, w: 810, h: 86})
	}
	return list
}

func (g *Game) updateOnline() {
	n := &g.net
	hit := -1
	n.focus, hit = g.navigate(g.onlineButtons(), n.focus)
	if hit < 0 {
		if g.leaving() {
			g.openMenu()
		}
		return
	}
	g.sound.blipAccept()
	switch hit {
	case netLAN, netServer:
		if server := hit == netServer; server != n.server || n.client == nil {
			n.server, n.page = server, 0
			n.say("", false)
			g.showRooms()
		}
	case netCreate:
		if n.canCreate() {
			g.openSetup(true)
		}
	case netAddress:
		n.address = []rune(g.set.Server)
		g.screen, n.focus = addressScreen, 0
	case netBack:
		g.openMenu()
	case netPrev:
		n.page = max(0, n.page-1)
	case netNext:
		n.page++ // fazlası visible'da kırpılır
	default:
		list := n.visible()
		if hit-netRows >= len(list) {
			return
		}
		e := list[hit-netRows]
		ask := online.Message{Kind: online.Join, Room: e.ID}
		if e.addr != "" {
			g.connect(e.addr, ask)
		} else if n.client != nil {
			n.client.Send(ask)
		}
	}
}

// --- Adres ekranı ---

var addressKeys = []string{"1234567890", "qwertyuiop", "asdfghjkl/", "zxcvbnm.-:"}

const maxAddress = 60

func addressButtons() []button { return keyboard(addressKeys, "Temizle") }

func (g *Game) updateAddress() {
	n := &g.net
	list := addressButtons()
	enter := pressed(ebiten.KeyEnter)
	hit := -1
	if n.focus, hit = g.navigate(list, n.focus); enter {
		hit = len(list) - 1
	}
	typeRune := func(r rune) {
		ok := r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == ':' || r == '/'
		if ok && len(n.address) < maxAddress {
			n.address = append(n.address, r)
		}
	}
	for _, r := range ebiten.AppendInputChars(nil) {
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		typeRune(r)
	}
	switch {
	case hit == len(list)-1:
		addr := string(n.address)
		g.sound.blipAccept()
		n.server = true
		if addr == "" {
			addr = pageHost()
		}
		if _, err := online.URL(addr); err != nil {
			n.say(err.Error(), true)
			n.hangUp()
			g.screen = onlineScreen
			return
		}
		g.set.Server = string(n.address)
		g.settingsChanged()
		n.hangUp()
		g.showRooms()
		return
	case hit == len(list)-2:
		n.address = nil
	case hit == len(list)-3 || erasing():
		n.address = n.address[:max(0, len(n.address)-1)]
	case hit >= 0:
		typeRune([]rune(list[hit].label)[0])
	}
	if hit >= 0 {
		g.sound.blipMove()
	}
	if g.leaving() {
		g.screen = onlineScreen
	}
}

// --- Oda ekranı ---

const (
	roomReady = iota
	roomLeave
)

func roomButtons(u ui) []button {
	list := []button{roomReady: {icon: iconDone, label: "Hazırım"}, roomLeave: {icon: iconLeave, label: "Odadan çık"}}
	row([]*button{&list[0], &list[1]}, u.size(300, 360), 588, min(96, u.size(64, 84)))
	return list
}

func (g *Game) updateRoom() {
	n := &g.net
	hit := -1
	n.focus, hit = g.navigate(roomButtons(g.ui()), n.focus)
	switch {
	case hit == roomLeave || hit < 0 && g.leaving():
		g.sound.blipAccept()
		g.leaveRoom()
	case hit == roomReady && n.client != nil && n.full() && !n.room.Ready[n.room.You]:
		g.sound.blipAccept()
		n.client.Send(online.Message{Kind: online.Ready})
	}
}

// full rakibin de odada olduğunu söyler.
func (n *netView) full() bool { return n.room.Looks[0] != nil && n.room.Looks[1] != nil }

func pulse(ticks int, clr color.NRGBA) color.NRGBA {
	clr.A = uint8(170 + 85*math.Sin(float64(ticks)*0.08))
	return clr
}
