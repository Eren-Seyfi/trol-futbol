package game

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"futbol/online"
	"futbol/sim"
	"futbol/team"
)

// scene görüntüsü alınacak bir andır. set yeni açılmış bir oyunu o ana getirir.
type scene struct {
	name string
	set  func(*Game)
}

var scenes = []scene{
	{"menu", func(g *Game) {}},
	{"mac-kur", func(g *Game) { g.openSetup(false) }},
	{"iki-kisilik-kur", func(g *Game) {
		g.choice = choiceTwoPlayer
		g.openSetup(false)
	}},
	{"rakip-kulup", func(g *Game) { g.sampleRival("GALATASARAY") }},
	{"rakip-milli", func(g *Game) { g.sampleRival("BREZİLYA") }},
	{"rakip-kurmaca", func(g *Game) { g.sampleRival("MAVİKENT") }},
	{"rakip-rastgele", func(g *Game) { g.sampleRival("") }},
	{"rakip-kuruldu", func(g *Game) {
		g.sampleRival("REAL MADRID")
		g.closeRival()
	}},
	{"mac-rakip", func(g *Game) {
		g.set.Rival = "FENERBAHÇE"
		g.sampleMatch()
		for i := range g.match.Players { // topu rakibin forvetine ver
			if p := &g.match.Players[i]; p.Team == sim.Away && p.Slot == sim.TeamSize-1 {
				g.match.Owner, g.match.Ball.Pos = i, p.Pos
			}
		}
	}},
	{"trol-kur", func(g *Game) {
		g.openSetup(false)
		g.setCrazy(true)
		g.setup.note = "Eşya yağar, taraftar sahaya dalar, tekme ve çalım serbest!"
	}},
	{"trol-esyalar", func(g *Game) {
		g.setCrazy(true)
		g.openItems()
	}},
	{"trol-esya-secimi", func(g *Game) {
		g.set.Banned = sim.AllItems &^ (1<<sim.Anvil | 1<<sim.Sock | 1<<sim.Pie | 1<<sim.Fish | 1<<sim.Cactus)
		g.setCrazy(true)
		g.openItems()
		g.samplePreview(sim.Slipper, 85)
	}},
	{"trol-kopek-tanitim", func(g *Game) { g.samplePreview(sim.DogComes, 120) }},
	{"trol-taraftar-tanitim", func(g *Game) { g.samplePreview(sim.FansInvade, 88) }},
	{"trol-hile-tanitim", func(g *Game) { g.samplePreview(sim.Tricks, 75) }},
	{"trol-ors-tanitim", func(g *Game) { g.samplePreview(sim.Anvil, 60) }},
	{"trol-muz-tanitim", func(g *Game) { g.samplePreview(sim.Banana, 85) }},
	{"trol-corap-tanitim", func(g *Game) { g.samplePreview(sim.Sock, 82) }},
	{"kapatma-onayi", func(g *Game) {
		g.sampleLeague(8, leagueTable)
		g.league = true
		g.sampleMatch()
		g.updateClosing(true)
	}},
	{"trol-mac", func(g *Game) { g.sampleCrazy(0) }},
	{"trol-mutlu", func(g *Game) { g.sampleCrazy(0.9) }},
	{"trol-kart", func(g *Game) {
		g.sampleUntil(func(m *sim.Match) bool { return m.Ref.Show > 0 && m.Ref.Show < 1.2 })
	}},
	{"trol-kirmizi", func(g *Game) {
		g.sampleUntil(func(m *sim.Match) bool { return m.Ref.Show > 0 && m.Ref.Show < 1.2 && m.Ref.Card == sim.RedCard })
	}},
	{"trol-kopek", func(g *Game) {
		g.sampleUntil(func(m *sim.Match) bool {
			x := m.Runners[sim.DogSlot].Pos.X
			return m.DogHasBall() && min(x, sim.FieldW-x) < 260
		})
	}},
	{"trol-kopek-golu", func(g *Game) {
		g.sampleUntil(func(m *sim.Match) bool { return m.Phase == sim.GoalScored && m.DogHasBall() })
		for range 25 {
			g.step([2]sim.Input{})
		}
	}},
	{"trol-hakem-telefonda", func(g *Game) {
		g.sampleUntil(func(m *sim.Match) bool { return m.Ref.Busy > 0.5 && m.Runners[sim.CatSlot].Pos.Y > 90 })
	}},
	{"trol-rakip-taraftar", func(g *Game) {
		g.sampleUntil(func(m *sim.Match) bool {
			r := &m.Runners[sim.FanSlot]
			return r.Kind == sim.Invader && r.Team == sim.Away && r.Pos.Y > 50 && g.crazy.alarm > 60 && g.crazy.alarm%32 > 20
		})
	}},
	{"trol-iki-kisilik", func(g *Game) {
		g.sampleCrazy(-0.9)
		g.humans = 2
	}},
	{"oda-kur", func(g *Game) {
		g.set.Rules = sim.Rules{Players: 3, Halves: 1, Seconds: 300, Goals: 5}
		g.set.Saved = [savedRules]sim.Rules{g.set.Rules, {Players: 7, Halves: 4, Seconds: 90}, {Players: 2, Halves: 3, Seconds: 30, Goals: 10}}
		g.openSetup(true)
	}},
	{"sahaya-cikis", func(g *Game) {
		g.startMatch()
		for range 125 {
			g.ticks++
			g.step([2]sim.Input{})
		}
	}},
	{"mac", func(g *Game) { g.sampleMatch() }},
	{"mac-kalabalik", func(g *Game) {
		g.set.Rules = sim.Rules{Players: 7, Halves: 3, Seconds: 120, Goals: 5}
		g.sampleMatch()
	}},
	{"tezahurat", func(g *Game) {
		g.sampleMatch()
		g.crowd.start(g, sim.Home, true)
		g.crowd.chant = 130
	}},
	{"gol", func(g *Game) {
		g.sampleMatch()
		g.match.Phase, g.match.LastScorer, g.match.Score = sim.GoalScored, sim.Home, [2]int{1, 0}
		g.scorer = g.sides[sim.Home].cards[4].Name
		g.crowd.goalAge = 60
		g.burst(sim.Home)
		for range 30 {
			g.updateConfetti()
		}
	}},
	{"duraklatma", func(g *Game) {
		g.sampleMatch()
		g.paused = true
	}},
	{"mac-sonu", func(g *Game) {
		g.sampleMatch()
		g.match.Phase, g.match.Score, g.resultAge = sim.FullTime, [2]int{3, 1}, resultDelay
		g.reward = team.Reward{Coins: 150, Fans: 12}
	}},
	{"mac-sonu-golculer", func(g *Game) {
		g.set.Rival = "GALATASARAY"
		g.sampleMatch()
		g.match.Phase, g.match.Score, g.resultAge = sim.FullTime, [2]int{3, 2}, resultDelay
		mine, his := g.sides[sim.Home].cards, g.sides[sim.Away].cards
		g.goals = []team.Goal{{Who: mine[4].Name, Minute: 12}, {Away: true, Who: his[4].Name, Minute: 23}, {Who: mine[4].Name, Minute: 45},
			{Away: true, Own: true, Minute: 61}, {Who: mine[2].Name, Minute: 88}}
		g.reward = team.Reward{Coins: 150, Fans: 12}
	}},
	{"lig-yeni", func(g *Game) { g.sampleLeague(0, leagueTable) }},
	{"lig-puan", func(g *Game) { g.sampleLeague(8, leagueTable) }},
	{"lig-skor", func(g *Game) { g.sampleLeague(8, leagueScores) }},
	{"lig-fikstur", func(g *Game) {
		g.sampleLeague(8, leagueScores)
		g.leagueView.week = 8
	}},
	{"lig-golculer", func(g *Game) { g.sampleLeague(8, leagueScorers) }},
	{"lig-bitti", func(g *Game) { g.sampleLeague(team.LeagueWeeks, leagueTable) }},
	{"lig-hukmen", func(g *Game) {
		g.sampleLeague(8, leagueTable)
		g.club.Forfeit(rand.New(rand.NewPCG(6, 6)))
		g.openLeague()
		g.leagueView.tab = leagueScores
	}},
	{"lig-duraklatma", func(g *Game) {
		g.sampleLeague(8, leagueTable)
		g.league = true
		g.sampleMatch()
		g.paused = true
	}},
	{"lig-mac-kur", func(g *Game) {
		g.sampleLeague(8, leagueTable)
		g.league = true
		g.openSetup(false)
	}},
	{"online-yerel", func(g *Game) { g.sampleRooms(false) }},
	{"online-sunucu", func(g *Game) { g.sampleRooms(true) }},
	{"online-adres", func(g *Game) { g.screen = addressScreen }},
	{"oda-bekleme", func(g *Game) { g.sampleRoom(false) }},
	{"oda", func(g *Game) { g.sampleRoom(true) }},
	{"takimim", func(g *Game) { g.openClub(clubScreen) }},
	{"takim-adi", func(g *Game) {
		g.clubView.name = []rune(g.club.Name)
		g.openClub(nameScreen)
	}},
	{"logo", func(g *Game) { g.openPaint() }},
	{"bayrak", func(g *Game) {
		g.openPaint()
		g.paint.tab = flagTab
	}},
	{"forma", func(g *Game) {
		g.openPaint()
		g.paint.tab = kitTab
	}},
	{"kadro", func(g *Game) { g.openSquad() }},
	{"transfer", func(g *Game) { g.openShop() }},
	{"taraftarlar", func(g *Game) { g.openClub(fansScreen) }},
	{"ses-testi", func(g *Game) { g.openSoundTest() }},
	{"ayarlar-ses", settingsScene(0)},
	{"ayarlar-oynanis", settingsScene(1)},
	{"ayarlar-dokunmatik", settingsScene(touchTab)},
	{"ayarlar-menu", settingsScene(menuTab)},
	{"ayarlar-test", settingsScene(testTab)},
	{"test-menu", func(g *Game) { g.sampleTest() }},
	{"test-transfer", func(g *Game) {
		g.sampleTest()
		g.openShop()
	}},
	{"test-mac", func(g *Game) {
		g.sampleTest()
		g.sampleMatch()
		g.match.Frozen[sim.Away] = true
		for range 30 {
			g.match.Step([2]sim.Input{})
		}
	}},
	{"dugme-yerlesimi", func(g *Game) { g.openLayout() }},
}

func settingsScene(tab int) func(*Game) {
	return func(g *Game) {
		g.openSettings()
		g.setView.tab = tab
	}
}

func (g *Game) sampleTest() {
	g.set.Test = 1
	g.openClubFile()
}

// sampleCrazy bir trol maçını, sahada bir taraftar varken ve biri yere
// düşmüşken yakalar. mood ev sahibi tribünün keyfidir.
func (g *Game) sampleCrazy(mood float64) {
	g.set.Rules.Crazy, g.set.Rules.Seconds = true, 600
	g.startMatch()
	busy := func() bool {
		down := 0
		for i := range g.match.Players {
			if g.match.Players[i].Down > 0.4 {
				down++
			}
		}
		fresh := len(g.crazy.pops) > 0 && g.crazy.pops[0].age < 40
		return fresh && down > 0 && g.match.Runners[sim.FanSlot].Pos.Y > 60
	}
	for range 60 * 600 {
		if g.ticks++; busy() && g.match.Phase == sim.Playing {
			break
		}
		g.step([2]sim.Input{})
	}
	g.match.Mood = [2]float64{mood, -mood}
}

// sampleUntil trol maçını aranan an gelene kadar oynatır; gelmezse yenisine başlar.
func (g *Game) sampleUntil(now func(*sim.Match) bool) {
	g.set.Rules.Crazy, g.set.Rules.Seconds = true, 300
	for range 20 {
		g.startMatch()
		for g.match.Phase != sim.FullTime {
			g.ticks++
			if g.step([2]sim.Input{}); now(g.match) {
				return
			}
		}
	}
}

// sampleLeague ligde weeks hafta oynatır ve verilen sekmeyi açar.
func (g *Game) sampleLeague(weeks, tab int) {
	rng := rand.New(rand.NewPCG(5, 5))
	g.club.OpenLeague(rng)
	for w := range weeks {
		var goals []team.Goal
		for k := range rng.IntN(5) {
			goals = append(goals, team.Goal{Who: g.club.Card(2 + rng.IntN(3)).Name, Minute: 10 + 18*k})
		}
		if w%3 > 0 {
			goals = append(goals, team.Goal{Away: true, Who: g.club.League.Next().Cards[4].Name, Minute: 77})
		}
		g.club.PlayWeek(goals, rng)
	}
	g.openLeague()
	g.leagueView.tab = tab
}

// samplePreview seçeneğin tanıtımını açıp steps kare oynatır.
func (g *Game) samplePreview(kind sim.ItemKind, steps int) {
	g.setCrazy(true)
	g.openItems()
	v := &g.itemsView
	v.hot = itemsList + slices.Index(picks, kind)
	v.focus = v.hot
	v.show.open(g, kind)
	for range steps {
		v.show.step()
	}
}

func (g *Game) sampleRival(name string) {
	g.set.Rival = name
	g.openRival()
}

// sampleMatch maçı başlatır ve oyuncular sahaya dağılsın diye biraz oynatır.
func (g *Game) sampleMatch() {
	g.startMatch()
	g.match.Step([2]sim.Input{{Pass: true}, {Pass: true}}) // sahaya çıkışı atla
	for range 200 {
		g.match.Step([2]sim.Input{})
	}
}

func (g *Game) sampleRooms(server bool) {
	g.screen, g.net.server = onlineScreen, server
	if server {
		g.net.rooms = []online.RoomInfo{
			{ID: 1, Name: "YILDIZLAR", Players: 1, Rules: sim.DefaultRules},
			{ID: 2, Name: "ÇINAR SK", Players: 2, Playing: true, Rules: sim.Rules{Players: 3, Halves: 1, Seconds: 300, Goals: 5}},
		}
	}
}

func (g *Game) sampleRoom(full bool) {
	me, rival := g.club.Look(), team.New().Look()
	rival.Name, rival.Kit.Main = "MAVİLER", 10
	g.net.room = online.Message{Looks: [2]*team.Look{&me}, Rules: sim.DefaultRules}
	if full {
		g.net.room.Looks[1], g.net.room.Ready[0] = &rival, true
	}
	g.dressRoom()
	g.screen = roomScreen
}

// device görüntülerin alındığı ekrandır.
type device struct {
	dir   string
	w, h  int
	touch bool
}

var devices = []device{{"bilgisayar", 1280, 720, false}, {"telefon", 2400, 1080, true}}

// Screenshots bütün ekranların görüntüsünü dir/bilgisayar ve dir/telefon
// klasörlerine PNG olarak yazar. Kayıtlı ayarlar ve takım okunmaz, değişmez.
func Screenshots(dir string) error {
	for _, d := range devices {
		if err := os.MkdirAll(filepath.Join(dir, d.dir), 0o755); err != nil {
			return err
		}
	}
	// Ebitengine çizmek için pencere ister; içinde son görüntü durur.
	err := ebiten.RunGameWithOptions(&camera{dir: dir}, &ebiten.RunGameOptions{InitUnfocused: true})
	if err != nil {
		return err
	}
	fmt.Printf("%d görüntü: %s\n", len(devices)*len(scenes), dir)
	return nil
}

// camera her karede bir görüntü alır.
type camera struct {
	dir  string
	n    int
	last *ebiten.Image
	err  error
}

func (c *camera) Layout(int, int) (int, int) { return Width, Height }

func (c *camera) Update() error {
	if c.err != nil {
		return c.err
	}
	if ebiten.IsWindowBeingClosed() {
		return errors.New("pencere kapatıldı, görüntüler yarım kaldı")
	}
	if c.n == len(devices)*len(scenes) {
		return ebiten.Termination
	}
	return nil
}

func (c *camera) Draw(screen *ebiten.Image) {
	if c.err == nil && c.n < len(devices)*len(scenes) {
		c.err = c.shoot(devices[c.n/len(scenes)], scenes[c.n%len(scenes)])
		c.n++
	}
	if c.last != nil {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		size := c.last.Bounds().Size()
		k := min(Width/float64(size.X), Height/float64(size.Y))
		op.GeoM.Scale(k, k)
		screen.DrawImage(c.last, op)
	}
}

func (c *camera) shoot(d device, s scene) error {
	g := newGame()
	g.touch.active = d.touch
	g.view = fit(float64(d.w), float64(d.h))
	s.set(g)
	g.showTricks()
	g.sound = &speaker{} // "ses yok" uyarısı görünmesin

	if c.last != nil {
		c.last.Deallocate()
	}
	c.last = ebiten.NewImage(d.w, d.h)
	g.Draw(c.last)
	img := image.NewRGBA(c.last.Bounds())
	c.last.ReadPixels(img.Pix)

	f, err := os.Create(filepath.Join(c.dir, d.dir, s.name+".png"))
	if err != nil {
		return err
	}
	return errors.Join(png.Encode(f, img), f.Close())
}
