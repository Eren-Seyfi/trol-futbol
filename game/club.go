package game

import (
	"fmt"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/team"
)

// clubView takım ekranlarının ortak durumudur.
type clubView struct {
	focus int
	note  string // son işlemin sonucu
	bad   bool

	name []rune // isim ekranında yazılan

	squad squadView
	shop  shopView
}

// say alttaki bilgi satırını değiştirir.
func (v *clubView) say(note string, err error) {
	v.note, v.bad = note, err != nil
	if err != nil {
		v.note = err.Error()
	}
}

// openClub takım ekranlarından birini açar.
func (g *Game) openClub(s screenID) {
	g.screen = s
	g.clubView.focus, g.clubView.note = 0, ""
}

const (
	hubName = iota
	hubPaint
	hubSquad
	hubShop
	hubFans
	hubBack
)

func hubButtons(u ui) []button {
	list := []button{
		hubName:  {icon: iconKeys, label: "Takımın adı"},
		hubPaint: {icon: iconPalette, label: "Logo, bayrak, forma"},
		hubSquad: {icon: iconShirt, label: "Kadro"},
		hubShop:  {icon: iconCart, label: "Transfer"},
		hubFans:  {icon: iconCrowd, label: "Taraftarlar"},
		hubBack:  {icon: iconBack, label: "Ana menü"},
	}
	for i := range list {
		b := &list[i]
		b.x, b.y, b.w, b.h = 790, 112+float64(i)*88, 400, min(82, u.size(60, 76))
	}
	return list
}

func (g *Game) updateHub() {
	v := &g.clubView
	hit := -1
	if v.focus, hit = g.navigate(hubButtons(g.ui()), v.focus); hit >= 0 {
		g.sound.blipAccept()
	}
	switch {
	case hit == hubName:
		v.name = []rune(g.club.Name)
		g.openClub(nameScreen)
	case hit == hubPaint:
		g.openPaint()
	case hit == hubSquad:
		g.openSquad()
	case hit == hubShop:
		g.openShop()
	case hit == hubFans:
		g.openClub(fansScreen)
	case hit == hubBack || g.leaving():
		g.openMenu()
	}
}

// drawCoins sağ üst köşede parayı gösterir.
func (g *Game) drawCoins(c canvas) {
	s := itoa(g.club.Coins)
	if g.club.Test {
		s = "∞"
	}
	c.text(s, 1240, 40, 26, text.AlignEnd, gold)
	c.icon(iconCoins, 1240-textWidth(s, 26)-24, 39, 26, gold)
}

func (g *Game) title(c canvas, s string) {
	c.dim()
	c.text(s, 40, 40, 38, text.AlignStart, white)
	g.drawCoins(c)
}

func (g *Game) drawHub(c canvas) {
	club := g.club
	g.title(c, "TAKIMIM")
	c.rect(80, 110, 660, 520, panelBack)
	c.rect(80, 110, 660, 6, paletteColor(club.Kit.Main))
	c.image(g.logo, 120, 150, 216, 216)
	c.image(g.flag, 120, 400, 216, 144)
	c.frame(120, 400, 216, 144, 2, touchEdge)
	c.fit(club.Name, 380, 178, 42, 340, text.AlignStart, white)
	rows := []struct {
		icon       icon
		name, text string
	}{
		{iconStar, "Güç", itoa(club.Strength(club.Active))},
		{iconShirt, "Oyuncu", itoa(len(club.Owned))},
		{iconCrowd, "Taraftar", itoa(club.Fans)},
		{iconTrophy, "G / B / M", fmt.Sprintf("%d / %d / %d", club.Won, club.Drawn, club.Lost)},
	}
	for i, r := range rows {
		y := 240 + float64(i)*42
		c.icon(r.icon, 394, y, 24, gold)
		c.text(r.name, 420, y, 20, text.AlignStart, muted)
		c.text(r.text, 700, y, 22, text.AlignEnd, white)
	}
	for i := range 5 {
		c.figure(420+float64(i)*62, 600, 2.6, cardLook(club.Card(i), club.Kit))
	}
	for i, b := range hubButtons(g.ui()) {
		b.draw(c, g.ui().size(22, 25), g.lit(i, g.clubView.focus))
	}
	c.text("Zorluk seçip maç yap: kazandıkça para ve taraftar gelir", designW/2, 668, 18, text.AlignCenter, muted)
}

// İsim ekranı: telefonda fiziksel klavye olmadığı için harfler ekrandadır.
var nameKeys = []string{"1234567890", "QWERTYUIOPĞÜ", "ASDFGHJKLŞİ", "ZXCVBNMÖÇ"}

func nameButtons() []button { return keyboard(nameKeys, "Boşluk") }

// keyboard ekran klavyesidir. Son üç düğme hep Sil, wide ve Tamam'dır.
func keyboard(rows []string, wide string) []button {
	var list []button
	for r, row := range rows {
		keys := []rune(row)
		for i, k := range keys {
			x := designW/2 + (float64(i)-float64(len(keys))/2)*94 + 4
			list = append(list, button{x, 250 + float64(r)*80, 86, 72, "", string(k)})
		}
	}
	return append(list,
		button{150, 580, 240, 80, iconDelete, "Sil"},
		button{410, 580, 460, 80, "", wide},
		button{890, 580, 240, 80, iconDone, "Tamam"})
}

func (g *Game) updateName() {
	v := &g.clubView
	list := nameButtons()
	// Enter burada odaktaki harfe değil Tamam'a basar; yazarken beklenen budur.
	enter := pressed(ebiten.KeyEnter)
	hit := -1
	if v.focus, hit = g.navigate(list, v.focus); enter {
		hit = len(list) - 1
	}
	for _, r := range ebiten.AppendInputChars(nil) {
		v.typeRune(r)
	}
	if erasing() {
		v.erase()
	}
	switch {
	case hit == len(list)-1:
		if name := team.CleanName(string(v.name)); name != "" {
			g.club.Name = name
			g.clubChanged()
		}
		g.sound.blipAccept()
		g.openClub(clubScreen)
		return
	case hit == len(list)-2:
		v.typeRune(' ')
	case hit == len(list)-3:
		v.erase()
	case hit >= 0:
		v.typeRune([]rune(list[hit].label)[0])
	}
	if hit >= 0 {
		g.sound.blipMove()
	}
	if g.leaving() { // kaydetmeden çık
		g.openClub(clubScreen)
	}
}

func (v *clubView) typeRune(r rune) {
	if len(v.name) < team.MaxName && (r == ' ' || unicode.IsLetter(r) || unicode.IsDigit(r)) {
		v.name = append(v.name, unicode.TurkishCase.ToUpper(r))
	}
}

// erasing silme tuşuna basıldığını, basılı tutulunca art arda bildirir.
func erasing() bool {
	n := inpututil.KeyPressDuration(ebiten.KeyBackspace)
	return n == 1 || n > 24 && n%4 == 0
}

func (v *clubView) erase() {
	if len(v.name) > 0 {
		v.name = v.name[:len(v.name)-1]
	}
}

func (g *Game) drawName(c canvas) {
	v := &g.clubView
	g.title(c, "TAKIMIN ADI")
	c.rect(designW/2-300, 120, 600, 90, panelBack)
	s := string(v.name)
	c.text(s, designW/2, 165, 48, text.AlignCenter, white)
	if g.ticks/30%2 == 0 {
		c.rect(designW/2+textWidth(s, 48)/2+6, 140, 4, 50, gold)
	}
	c.text(fmt.Sprintf("%d / %d", len(v.name), team.MaxName), designW/2+280, 228, 15, text.AlignEnd, muted)
	for i, b := range nameButtons() {
		b.draw(c, 24, g.lit(i, v.focus))
	}
}

// drawNote alttaki bilgi satırını çizer.
func (v *clubView) drawNote(c canvas, x, y float64, align text.Align) {
	clr := gold
	if v.bad {
		clr = colorBad
	}
	c.text(v.note, x, y, 17, align, clr)
}
