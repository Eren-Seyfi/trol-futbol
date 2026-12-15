package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/team"
)

// testSound ses testi ekranındaki bir satırdır. crowd sıfırdan büyükse satır
// tek seferlik ses değil, açılıp kapanan tribün uğultusudur.
type testSound struct {
	name  string
	clip  func(s *speaker) (clip []byte, volume float64)
	crowd float64
}

// event maçtaki bir olayın sesidir; seviyesi maçtakiyle aynıdır.
func event(kind sim.EventKind, power float64, conceded bool) func(*speaker) ([]byte, float64) {
	return func(s *speaker) ([]byte, float64) {
		return s.eventSound(sim.Event{Kind: kind, Power: power}, conceded)
	}
}

var testSounds = []testSound{
	{name: "GOL! (sen attın)", clip: event(sim.EvGoal, 1, false)},
	{name: "Yenen gol", clip: event(sim.EvGoal, 1, true)},
	{name: "Şut (sert)", clip: event(sim.EvKick, 1, false)},
	{name: "Pas (hafif)", clip: event(sim.EvKick, 0.35, false)},
	{name: "Kayma hamlesi", clip: event(sim.EvLunge, 1, false)},
	{name: "Top kapma", clip: event(sim.EvSteal, 1, false)},
	{name: "Kaleci kurtarışı", clip: event(sim.EvSave, 0.7, false)},
	{name: "Oyuncudan sekme", clip: event(sim.EvBlock, 0.8, false)},
	{name: "Direk", clip: event(sim.EvPost, 0.8, false)},
	{name: "Duvar", clip: event(sim.EvWall, 0.5, false)},
	{name: "Düdük: santra", clip: event(sim.EvWhistle, 1, false)},
	{name: "Düdük: devre arası", clip: event(sim.EvHalfWhistle, 1, false)},
	{name: "Düdük: maç sonu", clip: event(sim.EvFullWhistle, 1, false)},
	{name: "Trol modu: kafaya terlik", clip: event(sim.EvBonk, 1, false)},
	{name: "Trol modu: domates", clip: event(sim.EvSplat, 1, false)},
	{name: "Trol modu: muz kabuğu", clip: event(sim.EvSlip, 1, false)},
	{name: "Trol modu: çalım", clip: event(sim.EvTrick, 1, false)},
	{name: "Trol modu: sahaya dalan", clip: event(sim.EvInvade, 1, false)},
	{name: "Trol modu: köpek", clip: event(sim.EvBark, 1, false)},
	{name: "Trol modu: kedi", clip: event(sim.EvMeow, 1, false)},
	{name: "Düdük: kart", clip: event(sim.EvCard, 1, false)},
	{name: "Düdük: oyuncu değişikliği", clip: event(sim.EvSub, 1, false)},
	{name: "Tezahürat: insan sesi", clip: func(s *speaker) ([]byte, float64) { return s.voices, voiceVolume * s.crowdGain }},
	{name: "Tezahürat: alkış", clip: func(s *speaker) ([]byte, float64) { return s.claps, clapVolume * s.crowdGain }},
	{name: "Tezahürat: davul", clip: func(s *speaker) ([]byte, float64) { return s.cheers[team.Drum], drumVolume * s.crowdGain }},
	{name: "Tezahürat: trampet", clip: func(s *speaker) ([]byte, float64) { return s.cheers[team.Snare], snareVolume * s.crowdGain }},
	{name: "Tezahürat: düdük", clip: func(s *speaker) ([]byte, float64) { return s.cheers[team.Whistle], whistleVolume * s.crowdGain }},
	{name: "Menü: seçim", clip: func(s *speaker) ([]byte, float64) { return s.move, blipVolume * s.effectGain }},
	{name: "Menü: onay", clip: func(s *speaker) ([]byte, float64) { return s.accept, blipVolume * s.effectGain }},
	{name: "Tribün: sakin (aç/kapat)", crowd: crowdCalm},
	{name: "Tribün: heyecanlı (aç/kapat)", crowd: crowdCalm + crowdExcited},
}

const sequenceGap = 25 // sırayla çalarken iki ses arasındaki bekleme (kare)

// soundTest ses testi ekranının durumudur.
type soundTest struct {
	selected int
	playing  int // çalan satır, yoksa -1
	player   *audio.Player
	crowd    float64 // açık olan tribün düzeyi
	sequence bool    // hepsini sırayla çalıyor
	gap      int
}

func (g *Game) openSoundTest() {
	g.screen = soundScreen
	g.test = soundTest{playing: -1}
}

// stop çalan tek seferlik sesi keser.
func (t *soundTest) stop() {
	if t.player != nil {
		t.player.Close()
	}
	t.player, t.playing = nil, -1
}

// play seçili satırı çalar; önceki ses kesilir ki karşılaştırmak kolay olsun.
func (t *soundTest) play(s *speaker, i int) {
	t.selected = i
	if s == nil {
		return
	}
	row := testSounds[i]
	if row.crowd > 0 {
		if t.crowd == row.crowd {
			t.crowd = 0
		} else {
			t.crowd = row.crowd
		}
		return
	}
	t.stop()
	clip, volume := row.clip(s)
	if t.player = s.play(clip, volume); t.player != nil {
		t.playing = i
	}
}

func (g *Game) updateSoundTest() {
	t := &g.test
	n := len(testSounds)
	if t.player != nil && !t.player.IsPlaying() {
		t.stop()
		t.gap = sequenceGap
	}

	choose := -1
	if i := g.mouse.over(soundRows()); i >= 0 {
		if g.mouse.moved {
			t.selected = i
		}
		if g.mouse.click {
			choose = i
		}
	}
	button := g.mouse.clicked(soundButtons(t.sequence, g.ui()))
	switch {
	case button == soundBack || g.escape || pressed(ebiten.KeyM, ebiten.KeyBackspace) || g.pads.pressed(padBack, padShoot):
		t.stop()
		g.openMenu()
		return
	case pressed(ebiten.KeyArrowUp, ebiten.KeyW) || g.pads.move < 0:
		t.selected = (t.selected + n - 1) % n
	case pressed(ebiten.KeyArrowDown, ebiten.KeyS) || g.pads.move > 0:
		t.selected = (t.selected + 1) % n
	case pressed(ebiten.KeyArrowRight, ebiten.KeyD):
		t.selected = min(n-1, t.selected+testRows)
	case pressed(ebiten.KeyArrowLeft, ebiten.KeyA):
		t.selected = max(0, t.selected-testRows)
	case pressed(ebiten.KeyEnter, ebiten.KeySpace) || g.pads.pressed(padPass):
		choose = t.selected
	case button == soundAll || pressed(ebiten.KeyH) || g.pads.pressed(padStart):
		if t.sequence = !t.sequence; t.sequence {
			t.crowd = 0
			t.play(g.sound, 0)
		} else {
			t.stop()
		}
		return
	}
	if choose >= 0 {
		t.sequence = false
		t.play(g.sound, choose)
		return
	}
	if t.sequence && t.player == nil {
		if t.gap--; t.gap > 0 {
			return
		}
		next := t.selected + 1
		if next >= n || testSounds[next].crowd > 0 { // sürekli sesler sıraya girmez
			t.sequence = false
			return
		}
		t.play(g.sound, next)
	}
}

// Satırların ekrandaki yerleşimi.
const (
	testRows = 11 // sütun başına
	testTop  = 152.0
	testStep = 39.0
	testH    = 35.0
	testW    = 392.0
)

func testRowPos(i int) (x, y float64) {
	return 37 + float64(i/testRows)*(testW+15), testTop + float64(i%testRows)*testStep
}

// soundRows ses satırlarının tıklanabilir alanlarıdır.
func soundRows() []button {
	list := make([]button, len(testSounds))
	for i, row := range testSounds {
		x, y := testRowPos(i)
		list[i] = button{x, y, testW, testH, iconPlay, row.name}
	}
	return list
}

// Ses testinin altındaki düğmeler.
const (
	soundBack = iota
	soundAll
)

func soundButtons(playing bool, u ui) []button {
	all := sign{iconPlay, "Hepsini çal (H)"}
	if playing {
		all = sign{iconStop, "Durdur (H)"}
	}
	list := []button{
		soundBack: {icon: iconBack, label: "Geri (Esc)"},
		soundAll:  {icon: all.icon, label: all.label},
	}
	row([]*button{&list[0], &list[1]}, u.size(240, 320), 596, u.size(36, 84))
	return list
}

func (g *Game) drawSoundTest(c canvas) {
	const cx = designW / 2
	t := &g.test
	c.dim()
	c.text("SES TESTİ", cx, 62, 54, text.AlignCenter, white)
	note, clr := "Sesler maçtakiyle aynı seviyede çalar", muted
	if g.sound == nil {
		note, clr = "Ses aygıtı yok ya da oyun -sessiz ile açıldı", gold
	} else if g.sound.muted {
		note, clr = "Ses kapalı: açmak için N", gold
	}
	c.text(note, cx, 122, 18, text.AlignCenter, clr)

	for i, row := range testSounds {
		x, y := testRowPos(i)
		back, ink2 := panelBack, white
		if i == t.selected {
			back, ink2 = gold, ink
		}
		c.rect(x, y, testW, testH, back)
		c.fit(row.name, x+50, y+testH/2, 20, testW-130, text.AlignStart, ink2)
		state, mark := "", iconPlay
		if i == t.playing {
			state, mark = "çalıyor", iconSpeaker
		} else if row.crowd > 0 && row.crowd == t.crowd {
			state, mark = "açık", iconSpeaker
		}
		c.icon(mark, x+27, y+testH/2, 22, ink2)
		c.text(state, x+testW-20, y+testH/2, 16, text.AlignEnd, ink2)
	}
	list := soundButtons(t.sequence, g.ui())
	over := g.mouse.over(list)
	for i, b := range list {
		b.label = g.plain(b.label)
		b.draw(c, g.ui().size(18, 26), i == over)
	}
	if g.touch.active {
		return
	}
	c.text("Fare veya Enter: çal   Yön tuşları: seç   N: ses", cx, 676, 16, text.AlignCenter, white)
	if len(g.pads.ids) > 0 {
		c.text("Kol: A çal   Start hepsini çal   B geri", cx, 700, 15, text.AlignCenter, muted)
	}
}
