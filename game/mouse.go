package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// focusGuard pencereyi öne getirmek için yapılan tıklamanın, altındaki
// düğmeye de basmasını önler (kare).
const focusGuard = 10

// mouse farenin bu karedeki durumudur; x ve y tasarım koordinatındadır.
type mouse struct {
	x, y    float64
	moved   bool
	click   bool
	down    bool           // düğme ya da parmak basılı
	finger  ebiten.TouchID // izlenen parmak
	raw     [2]int         // önceki ham konum
	focused int            // pencere kaç karedir önde
}

func (m *mouse) update(v view) {
	cx, cy := ebiten.CursorPosition()
	m.moved = m.raw != [2]int{cx, cy}
	m.raw = [2]int{cx, cy}
	m.x, m.y = (float64(cx)-v.ox)/v.scale, (float64(cy)-v.oy)/v.scale
	if m.focused++; !ebiten.IsFocused() {
		m.focused = 0
	}
	m.down = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	m.click = m.focused > focusGuard && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
}

// follow parmağı fare gibi izler: yeni dokunuş tıklama, sürükleme harekettir.
func (m *mouse) follow(t *touch) {
	if f := t.tap; f != nil {
		m.finger = f.id
		m.x, m.y, m.moved, m.click, m.down = f.x, f.y, true, true, true
	} else if f := find(t.fingers, m.finger); f != nil {
		m.x, m.y, m.moved, m.down = f.x, f.y, true, true
	}
}

// repeater basılı tutulan düğmeyi art arda basılmış sayar.
type repeater struct{ on, ticks int }

const repeatDelay, repeatEvery = 24, 4 // kare

// hit basılan düğmenin sırasını verir, yoksa -1. again, basışın tutmaktan
// doğan bir tekrar olduğunu bildirir.
func (r *repeater) hit(m mouse, list []button) (i int, again bool) {
	if i := m.clicked(list); i >= 0 || m.click {
		r.on, r.ticks = i, 0
		return i, false
	}
	if !m.down || r.on < 0 || m.over(list) != r.on {
		r.on = -1
		return -1, false
	}
	r.ticks++
	if r.ticks < repeatDelay || r.ticks%repeatEvery != 0 {
		return -1, false
	}
	return r.on, true
}

// button tıklanabilir bir dikdörtgendir.
type button struct {
	x, y, w, h float64
	icon       icon
	label      string
}

// over farenin altındaki düğmenin sırasını verir, yoksa -1.
func (m mouse) over(list []button) int {
	for i, b := range list {
		if m.x >= b.x && m.x < b.x+b.w && m.y >= b.y && m.y < b.y+b.h {
			return i
		}
	}
	return -1
}

// clicked bu karede tıklanan düğmenin sırasını verir, yoksa -1.
func (m mouse) clicked(list []button) int {
	if !m.click {
		return -1
	}
	return m.over(list)
}

// buttons o an ekranda tıklanabilen düğmelerdir.
func (g *Game) buttons() []button {
	switch {
	case g.closing.open:
		return closingButtons(g.ui())
	case g.screen == menuScreen:
		return menuButtons(g.ui())
	case g.screen == settingsScreen:
		return settingsButtons(g.setView.tab)
	case g.screen == layoutScreen:
		return layoutButtons()
	case g.screen == clubScreen:
		return hubButtons(g.ui())
	case g.screen == nameScreen:
		return nameButtons()
	case g.screen == paintScreen:
		return g.paintButtons()
	case g.screen == squadScreen:
		return g.squadButtons()
	case g.screen == shopScreen:
		return g.shopButtons()
	case g.screen == fansScreen:
		return fansButtons()
	case g.screen == soundScreen:
		return append(soundRows(), soundButtons(g.test.sequence, g.ui())...)
	case g.screen == onlineScreen:
		return g.onlineButtons()
	case g.screen == addressScreen:
		return addressButtons()
	case g.screen == setupScreen:
		return g.setupButtons()
	case g.screen == rivalScreen:
		return g.rivalButtons()
	case g.screen == itemsScreen:
		return itemButtons()
	case g.screen == leagueScreen:
		return g.leagueButtons()
	case g.screen == roomScreen:
		return roomButtons(g.ui())
	case g.net.live && (g.paused || g.resultReady()):
		return g.netPanelButtons()
	case g.paused:
		list := pauseButtons(g.ui())
		if g.league {
			list[panelMenu].icon, list[panelMenu].label = iconLeave, "Maçtan çık (M)"
		}
		return list
	case g.resultReady() && g.league:
		return panelButtons(sign{iconTrophy, "Puan tablosu (Enter)"}, g.ui())
	case g.resultReady():
		return panelButtons(sign{iconAgain, "Tekrar oyna (Enter)"}, g.ui())
	}
	return append(g.toolButtons(), g.benches()...)
}

func (g *Game) updateCursor() {
	shape := ebiten.CursorShapeDefault
	if g.mouse.over(g.buttons()) >= 0 {
		shape = ebiten.CursorShapePointer
	}
	ebiten.SetCursorShape(shape)
}

// ui menü düğmelerinin ne büyüklükte çizileceğidir. big, parmakla basılacak
// kadar büyük düğme demektir; k oyuncunun ayarlardaki seçimidir (1 = %100).
type ui struct {
	big bool
	k   float64
}

func (g *Game) ui() ui {
	return ui{big: g.touch.active, k: float64(menuScaleMin+menuScaleStep*g.set.Menu) / 100}
}

// size fareyle ve parmakla kullanılan ölçüden uygun olanı, ayara göre büyütür.
func (u ui) size(mouse, finger float64) float64 {
	if u.big {
		return finger * u.k
	}
	return mouse * u.k
}

const menuTop, menuBottom = 190.0, 480.0

// menuButtons ana menüdür. Düğmeler büyüyünce iki sütuna geçer ki sığsın.
func menuButtons(u ui) []button {
	w, h, gap, bottom := u.size(260, 440), u.size(40, 96), 4.0, menuBottom
	cols, x := 1, designW/2-w/2
	if u.big || u.k > 1 {
		cols, gap = 2, u.size(5, 12)
		x = designW/2 - w - gap/2
	}
	if u.big { // dokunmatikte altta tuş listesi yoktur
		bottom = designH - 16
	}
	h = min(h, (bottom-menuTop+gap)/float64((choiceCount+cols-1)/cols)-gap)
	list := make([]button, len(choiceName))
	for i, name := range choiceName {
		list[i] = button{x + float64(i%cols)*(w+gap), menuTop + float64(i/cols)*(h+gap), w, h, choiceIcon[i], name}
	}
	return list
}

// Duraklatma ve maç sonu panelindeki düğmeler.
const (
	panelMain = iota // devam ya da tekrar oyna
	panelMenu
	panelSettings // yalnızca duraklatmada
)

// pauseButtons duraklatma panelidir; ayarlar ortada durur.
func pauseButtons(u ui) []button {
	list := append(panelButtons(sign{iconPlay, "Devam (Enter)"}, u), button{icon: iconGear, label: "Ayarlar (A)"})
	row([]*button{&list[panelMain], &list[panelSettings], &list[panelMenu]}, u.size(168, 250), list[0].y, list[0].h)
	return list
}

func panelButtons(main sign, u ui) []button {
	list := []button{
		panelMain: {icon: main.icon, label: main.label},
		panelMenu: {icon: iconHome, label: "Ana menü (M)"},
	}
	row([]*button{&list[0], &list[1]}, u.size(240, 290), 418, u.size(44, 84))
	return list
}

// row düğmeleri yan yana, ekranın ortasına dizer.
func row(list []*button, w, y, h float64) {
	const gap = 14
	x := designW/2 - (float64(len(list))*(w+gap)-gap)/2
	for i, b := range list {
		b.x, b.y, b.w, b.h = x+float64(i)*(w+gap), y, w, h
	}
}

// draw düğmeyi çizer; lit seçili ya da farenin altında demektir.
func (b button) draw(c canvas, size float64, lit bool) {
	clr, back := white, buttonBack
	if lit {
		clr, back = ink, gold
	}
	c.rect(b.x, b.y, b.w, b.h, back)
	b.drawFace(c, size, clr)
}

// drawFace düğmenin yalnızca ikonunu ve yazısını çizer.
func (b button) drawFace(c canvas, size float64, clr color.Color) {
	x, y := b.x+b.w/2, b.y+b.h/2
	if b.label == "" {
		c.icon(b.icon, x, y, size, clr)
		return
	}
	if b.icon != "" { // ikon ve yazı birlikte ortalanır
		side, gap := size*1.2, size*0.45
		w := side + gap + textWidth(b.label, size)
		if room := b.w - 16; w > room { // dar düğmede ikisi birden küçülür
			k := room / w
			size, side, gap, w = size*k, side*k, gap*k, room
		}
		c.icon(b.icon, x-w/2+side/2, y, side, clr)
		x += (side + gap) / 2
	}
	c.text(b.label, x, y, size, text.AlignCenter, clr)
}
