// Package game oyunun ekranlarını, girdilerini, çizimini ve sesini içerir.
package game

import (
	"errors"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"futbol/sim"
	"futbol/team"
)

type screenID int

const (
	menuScreen screenID = iota
	matchScreen
	soundScreen
	settingsScreen
	layoutScreen
	clubScreen
	nameScreen
	paintScreen
	squadScreen
	shopScreen
	fansScreen
	onlineScreen
	addressScreen
	roomScreen
	setupScreen
	rivalScreen
	itemsScreen
	leagueScreen
)

// Menü satırları.
const (
	choiceMatch = iota // bilgisayara karşı
	choiceLeague
	choiceTwoPlayer
	choiceOnline
	choiceClub
	choiceSoundTest
	choiceSettings
	choiceCount
)

// resultDelay maç sonunda tuşların kısa süre yok sayılmasını sağlar; son anda
// şuta (Enter) basan oyuncu sonucu görmeden yeni maça geçmesin.
const resultDelay = 60 // kare

// ErrQuit oyuncunun oyundan çıkmak istediğini bildirir.
var ErrQuit = errors.New("çıkış")

// Game ekranları yönetir; maçın kendisi sim paketindedir.
type Game struct {
	screen     screenID
	match      *sim.Match // menüde arka planda oynayan gösteri maçı
	choice     int        // menüde seçili satır
	humans     int        // oynanan maçtaki insan sayısı
	resultAge  int        // maç biteli geçen kare
	waitShoot  [2]bool    // devam ettikten sonra şut tuşunun bırakılması beklenir
	paused     bool
	ticks      int
	confetti   []particle
	prevPhase  sim.Phase
	view       view
	pitch      layer
	sound      *speaker
	pads       pads
	test       soundTest
	set        settings
	setView    settingsView
	layout     layoutView
	club       *team.Club
	logo       *ebiten.Image // kulübün çizimleri
	flag       *ebiten.Image
	sides      [2]side
	crowd      crowd
	clubView   clubView
	paint      paintView
	net        netView
	setup      setupView
	rivalView  rivalView
	itemsView  itemsView
	closing    closing
	leagueView leagueView
	league     bool        // kurulan ya da oynanan maç lig maçı
	goals      []team.Goal // maçta atılan goller
	rival      *team.Rival // sahadaki (menüde gösteri maçındaki) rakip
	carrier    int         // topa son sahip olan oyuncu
	crazy      craziness
	scorer     string      // son golü atanın adı; bilinmiyorsa boş
	reward     team.Reward // son maçın kazandırdığı
	file       string      // ayar dosyası; boşsa kaydedilmez
	pace       int         // oyun hızı için biriken adım (yüzde)
	passed     [2]bool     // henüz işlenmemiş pas basışları
	tricked    [2]bool     // henüz işlenmemiş hile basışları
	subbed     [2]bool     // henüz işlenmemiş oyuncu değişiklikleri
	mouse      mouse
	touch      touch
	escape     bool // bu karede Esc ya da Android geri hareketi
	padLost    bool // duraklatma kol koptuğu için mi oldu
}

// New oyunu menüde başlatır.
func New(silent bool) *Game {
	g := newGame()
	if !silent {
		g.sound = newSpeaker()
		g.applySettings()
	}
	return g
}

func newGame() *Game {
	g := &Game{pads: pads{slots: [2]ebiten.GamepadID{noPad, noPad}}, touch: newTouch(), set: defaults, club: team.New()}
	g.logo, g.flag = artImage(g.club.Logo), artImage(g.club.Flag)
	g.applySettings()
	g.openMenu()
	return g
}

func (g *Game) openMenu() {
	g.net.close()
	g.screen, g.paused, g.humans, g.league = menuScreen, false, 0, false
	g.match = sim.NewMatch(sim.Normal, 0, rand.Uint64())
	g.dress()
	g.crowd.stop(g)
	g.confetti, g.prevPhase = nil, sim.Kickoff
}

func (g *Game) startMatch() {
	g.screen, g.paused = matchScreen, false
	level := sim.Difficulty(g.set.Level)
	g.humans = 1
	if g.choice == choiceTwoPlayer {
		level, g.humans = sim.Normal, 2
	}
	g.match = sim.NewMatch(level, g.humans, rand.Uint64())
	g.match.SetRules(g.set.Rules)
	g.dress()
	if g.humans == 1 { // iki kişilik maçta özellikler eşittir
		g.match.SetLineup(sim.Home, g.club.Lineup())
		g.match.SetLineup(sim.Away, g.rival.Lineup())
	}
	g.match.Enter()
	g.reward, g.goals = team.Reward{}, nil
	g.crowd.stop(g)
	g.match.ManualSwitch = g.set.Switch == 1
	g.pace, g.passed, g.tricked, g.subbed = 0, [2]bool{}, [2]bool{}, [2]bool{}
	g.crazy = craziness{}
	g.resultAge, g.waitShoot = 0, [2]bool{true, true}
	g.pads.slots = assign(g.pads.ids, g.humans)
	g.confetti, g.prevPhase = nil, sim.Kickoff
}

func pressed(keys ...ebiten.Key) bool {
	for _, k := range keys {
		if inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

func held(keys ...ebiten.Key) bool {
	for _, k := range keys {
		if ebiten.IsKeyPressed(k) {
			return true
		}
	}
	return false
}

// keymap bir oyuncunun tuşlarıdır.
type keymap struct {
	left, right, up, down, sprint, shoot, pass, trick []ebiten.Key
}

var (
	soloKeys = keymap{
		left:   []ebiten.Key{ebiten.KeyA, ebiten.KeyArrowLeft},
		right:  []ebiten.Key{ebiten.KeyD, ebiten.KeyArrowRight},
		up:     []ebiten.Key{ebiten.KeyW, ebiten.KeyArrowUp},
		down:   []ebiten.Key{ebiten.KeyS, ebiten.KeyArrowDown},
		sprint: []ebiten.Key{ebiten.KeyShiftLeft, ebiten.KeyShiftRight},
		shoot:  []ebiten.Key{ebiten.KeySpace},
		pass:   []ebiten.Key{ebiten.KeyE},
		trick:  []ebiten.Key{ebiten.KeyQ},
	}
	duoKeys = [2]keymap{
		{
			left:   []ebiten.Key{ebiten.KeyA},
			right:  []ebiten.Key{ebiten.KeyD},
			up:     []ebiten.Key{ebiten.KeyW},
			down:   []ebiten.Key{ebiten.KeyS},
			sprint: []ebiten.Key{ebiten.KeyShiftLeft},
			shoot:  []ebiten.Key{ebiten.KeySpace},
			pass:   []ebiten.Key{ebiten.KeyE},
			trick:  []ebiten.Key{ebiten.KeyQ},
		},
		{
			left:   []ebiten.Key{ebiten.KeyArrowLeft},
			right:  []ebiten.Key{ebiten.KeyArrowRight},
			up:     []ebiten.Key{ebiten.KeyArrowUp},
			down:   []ebiten.Key{ebiten.KeyArrowDown},
			sprint: []ebiten.Key{ebiten.KeyShiftRight},
			shoot:  []ebiten.Key{ebiten.KeyEnter},
			pass:   []ebiten.Key{ebiten.KeyBackspace},
			trick:  []ebiten.Key{ebiten.KeyControlRight, ebiten.KeyDelete},
		},
	}
)

func (k keymap) read() sim.Input {
	var in sim.Input
	if held(k.left...) {
		in.Move.X--
	}
	if held(k.right...) {
		in.Move.X++
	}
	if held(k.up...) {
		in.Move.Y--
	}
	if held(k.down...) {
		in.Move.Y++
	}
	in.Sprint = held(k.sprint...)
	in.Shoot = held(k.shoot...)
	in.Pass = pressed(k.pass...)
	in.Trick = pressed(k.trick...)
	return in
}

func (g *Game) readInputs() [2]sim.Input {
	in := [2]sim.Input{soloKeys.read()}
	if g.humans == 2 {
		in = [2]sim.Input{duoKeys[0].read(), duoKeys[1].read()}
	}
	for i := range g.humans {
		in[i].Sub = pressed(subKeys[i]...)
		in[i] = merge(in[i], g.pads.read(i))
		if in[i] != (sim.Input{}) && len(g.touch.fingers) == 0 {
			g.touch.active = false // tuş ya da kol kullanılıyor: ekran kalabalık olmasın
		}
		if i == 0 { // dokunmatik 1. oyuncunundur
			in[i] = merge(in[i], g.touch.read())
		}
		// Menüyü kapatan Enter/Space aynı basışta şut sayılmasın.
		g.waitShoot[i] = g.waitShoot[i] && in[i].Shoot
		in[i].Shoot = in[i].Shoot && !g.waitShoot[i]
	}
	g.readBench(&in)
	return in
}

func (g *Game) Update() error {
	if g.ticks++; g.ticks == 1 {
		g.openSettingsFile()
	}
	if pressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if pressed(ebiten.KeyN) && g.screen != nameScreen && g.screen != addressScreen {
		g.sound.toggleMute()
	}
	padLost := g.pads.update(g.humans)
	g.escape = backPressed.Swap(false) || pressed(ebiten.KeyEscape)
	g.mouse.update(g.view)
	g.touch.keep = append(g.toolButtons(), g.benches()...)
	g.showTricks()
	g.touch.update(g.view)
	g.mouse.follow(&g.touch)
	defer g.updateCursor()
	g.sound.ambience(g)
	defer suspended.Store(false)
	g.updateNet()
	if stop, err := g.updateClosing(ebiten.IsWindowBeingClosed()); stop {
		return err
	}
	switch g.screen {
	case menuScreen:
		return g.updateMenu()
	case settingsScreen:
		g.updateSettings()
	case layoutScreen:
		g.updateLayout()
	case soundScreen:
		g.updateSoundTest()
	case clubScreen:
		g.updateHub()
	case nameScreen:
		g.updateName()
	case paintScreen:
		g.updatePaint()
	case squadScreen:
		g.updateSquad()
	case shopScreen:
		g.updateShop()
	case fansScreen:
		g.updateFans()
	case onlineScreen:
		g.updateOnline()
	case addressScreen:
		g.updateAddress()
	case roomScreen:
		g.updateRoom()
	case setupScreen:
		g.updateSetup()
	case rivalScreen:
		g.updateRival()
	case itemsScreen:
		g.updateItems()
	case leagueScreen:
		g.updateLeague()
	case matchScreen:
		if g.net.live {
			g.updateNetMatch(padLost)
		} else {
			g.updateMatch(padLost)
		}
	}
	return nil
}

func (g *Game) updateMenu() error {
	list := menuButtons(g.ui())
	if i := g.mouse.over(list); i >= 0 && i != g.choice && (g.mouse.moved || g.mouse.click) {
		g.choice = i
		if !g.mouse.click {
			g.sound.blipMove()
		}
	}
	dx, dy := g.pads.side, g.pads.move
	switch {
	case pressed(ebiten.KeyArrowUp, ebiten.KeyW):
		dy = -1
	case pressed(ebiten.KeyArrowDown, ebiten.KeyS):
		dy = 1
	case pressed(ebiten.KeyArrowLeft, ebiten.KeyA):
		dx = -1
	case pressed(ebiten.KeyArrowRight, ebiten.KeyD):
		dx = 1
	}
	switch {
	case g.mouse.clicked(list) >= 0:
		g.accept()
		return nil
	case dx != 0 || dy != 0:
		next := neighbour(list, g.choice, dx, dy)
		if next == g.choice && dx == 0 { // en alttan en üste, en üstten en alta
			cols := 1
			if list[0].y == list[1].y { // iki sütun: aynı sütunda kal
				cols = 2
			}
			if next = g.choice % cols; dy < 0 { // sütunun en altı
				next += (choiceCount - 1 - next) / cols * cols
			}
		}
		if next != g.choice {
			g.choice = next
			g.sound.blipMove()
		}
	case pressed(ebiten.KeyEnter, ebiten.KeySpace) || g.pads.pressed(padPass, padStart):
		g.accept()
		return nil
	case g.escape && canQuit:
		return ErrQuit
	}
	g.step([2]sim.Input{})
	if g.match.Phase == sim.FullTime {
		g.openMenu()
	}
	return nil
}

// accept menüde seçili satırı açar.
func (g *Game) accept() {
	g.sound.blipAccept()
	switch g.choice {
	case choiceLeague:
		g.openLeague()
	case choiceOnline:
		g.openOnline()
	case choiceClub:
		g.openClub(clubScreen)
	case choiceSoundTest:
		g.openSoundTest()
	case choiceSettings:
		g.openSettings()
	default:
		g.openSetup(false)
	}
}

// resultReady maç sonu düğmelerinin çalışmaya başladığını bildirir.
func (g *Game) resultReady() bool {
	return g.screen == matchScreen && g.match.Phase == sim.FullTime && g.resultAge >= resultDelay
}

func (g *Game) updateMatch(padLost bool) {
	if g.match.Phase == sim.FullTime {
		g.updateConfetti()
		if g.resultAge++; !g.resultReady() {
			return
		}
		choice := g.mouse.clicked(g.buttons())
		switch {
		case choice == panelMain || pressed(ebiten.KeyEnter) || g.pads.pressed(padPass, padStart):
			if g.league { // hafta kapandı, bu maç tekrar oynanmaz
				g.openLeague()
			} else {
				g.startMatch()
			}
		case choice == panelMenu || g.escape || pressed(ebiten.KeyM) || g.pads.pressed(padBack):
			g.openMenu()
		}
		return
	}
	if g.paused {
		choice := g.mouse.clicked(g.buttons())
		switch {
		case choice == panelMain || g.escape || pressed(ebiten.KeyEnter) || g.pads.pressed(padPass, padStart):
			g.paused, g.waitShoot = false, [2]bool{true, true}
			g.sound.pauseChant(false)
		case choice == panelSettings || pressed(ebiten.KeyA) || g.pads.pressed(ebiten.StandardGamepadButtonRightTop):
			g.openSettings()
		case choice == panelMenu || pressed(ebiten.KeyM) || g.pads.pressed(padBack):
			if g.abandon() {
				g.openLeague()
			} else {
				g.openMenu()
			}
		}
		return
	}
	// Pencere odağı kaybolunca veya kol kopunca maç sensiz devam etmesin.
	if padLost || suspended.Load() || g.escape || g.touch.fresh[touchPause] || g.pads.pressed(padStart) || !ebiten.IsFocused() {
		g.paused, g.padLost = true, padLost
		g.sound.pauseChant(true)
		return
	}
	g.useTools()
	g.play(g.readInputs())
}

// play maçı seçilen hızda ilerletir. Fizik adımı hep aynıdır; yavaş oyunda
// bazı kareler atlanır, hızlı oyunda bazı karelerde iki adım atılır.
func (g *Game) play(in [2]sim.Input) {
	for i := range in { // atlanan karede basılan pas kaybolmasın
		g.passed[i] = g.passed[i] || in[i].Pass
		g.tricked[i] = g.tricked[i] || in[i].Trick
		g.subbed[i] = g.subbed[i] || in[i].Sub
	}
	for g.pace += speedPercent[g.set.Speed]; g.pace >= 100; g.pace -= 100 {
		for i := range in {
			in[i].Pass, g.passed[i] = g.passed[i], false
			in[i].Trick, g.tricked[i] = g.tricked[i], false
			in[i].Sub, g.subbed[i] = g.subbed[i], false
		}
		g.step(in)
	}
}

func (g *Game) step(in [2]sim.Input) {
	g.match.Step(in)
	if g.club.Test {
		for i := range g.match.Players { // insanların oyuncuları yorulmaz
			if p := &g.match.Players[i]; int(p.Team) < g.humans {
				p.Stamina = 1
			}
		}
	}
	g.settle()
}

// settle maçın son adımından sonra sesi, tribünü ve konfetiyi günceller.
func (g *Game) settle() {
	if g.screen == matchScreen { // menüdeki gösteri maçı sessizdir
		g.sound.match(g.match, g.humans == 1 && g.match.LastScorer != g.you())
		g.crowd.update(g)
		g.updateCrazy()
	}
	m := g.match
	if m.Owner >= 0 {
		g.carrier = m.Owner
	}
	if p := m.Phase; p != g.prevPhase {
		if p == sim.GoalScored {
			g.scorer = ""
			// Kendi kalesine giden topta son sahibi gol atmış sayılmaz.
			if m.DogHasBall() {
				g.scorer = team.DogName
			} else if g.carrier < len(m.Players) && m.Players[g.carrier].Team == m.LastScorer {
				g.scorer = g.card(&m.Players[g.carrier]).Name
			}
			if g.screen == matchScreen {
				g.noteGoal()
			}
			g.burst(g.match.LastScorer)
		}
		if p == sim.FullTime && g.screen == matchScreen {
			g.finish()
		}
		g.prevPhase = p
	}
	g.updateConfetti()
}

// finish biten tek kişilik maçı takımın hanesine yazar.
func (g *Game) finish() {
	g.crowd.stop(g)
	if g.humans != 1 || g.net.live {
		return
	}
	m := g.match
	g.reward = g.club.Finish(team.Result{
		For: m.Score[sim.Home], Against: m.Score[sim.Away],
		Level: sim.Difficulty(g.set.Level), Length: m.Played() / (2 * sim.HalfLength),
	})
	if g.league {
		g.reward.Coins += g.closeWeek()
	}
	g.clubChanged()
}
