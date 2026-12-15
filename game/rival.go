package game

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/team"
)

// rivalView rakip seçme ekranının durumudur.
type rivalView struct {
	tab, focus int
	pictures   map[*team.Rival]*ebiten.Image
}

// Düğme sırası: sekmeler, rastgele, tamam ve o sekmenin takımları.
const (
	rvRandom = int(team.KindCount) + iota
	rvDone
	rvTeams
)

// picture takımın listedeki resmidir: milli takımda bayrak, ötekilerde amblem.
func (v *rivalView) picture(r *team.Rival) *ebiten.Image {
	if img := v.pictures[r]; img != nil {
		return img
	}
	art := r.Logo
	if r.Kind == team.Nations {
		art = r.Flag
	}
	if v.pictures == nil {
		v.pictures = map[*team.Rival]*ebiten.Image{}
	}
	v.pictures[r] = artImage(art)
	return v.pictures[r]
}

// emblem resmi oranını bozmadan side kenarlı karenin ortasına çizer.
func (c canvas) emblem(img *ebiten.Image, x, y, side float64) {
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	k := side / max(w, h)
	c.image(img, x+(side-w*k)/2, y+(side-h*k)/2, w*k, h*k)
}

// shown açık sekmedeki takımlardır.
func (v *rivalView) shown() []*team.Rival {
	var list []*team.Rival
	for _, r := range team.Rivals {
		if int(r.Kind) == v.tab {
			list = append(list, r)
		}
	}
	return list
}

// openRival seçili rakibin sekmesini açar.
func (g *Game) openRival() {
	v := &g.rivalView
	v.tab, v.focus = 0, rvRandom
	if r, ok := team.FindRival(g.set.Rival); ok {
		v.tab = int(r.Kind)
		v.focus = rvTeams + slices.Index(v.shown(), r)
	}
	g.screen = rivalScreen
}

const (
	rivalX, rivalW   = 880.0, 360.0 // sağdaki tanıtım
	rivalCell        = 264.0
	rivalRowH        = 126.0
	rivalTop, rivalY = 84.0, 160.0
)

func (g *Game) rivalButtons() []button {
	var list []button
	for i, name := range team.KindNames {
		mark := []icon{iconSteal, iconFlag, iconPencil}[i]
		list = append(list, button{40 + float64(i)*(rivalCell+9), rivalTop, rivalCell, 64, mark, name})
	}
	list = append(list,
		button{rivalX, 556, rivalW, 64, iconShuffle, "Rastgele rakip"},
		button{rivalX, 632, rivalW, 64, iconDone, "Tamam"})
	for i := range g.rivalView.shown() {
		list = append(list, button{x: 40 + float64(i%3)*(rivalCell+9), y: rivalY + float64(i/3)*(rivalRowH+10), w: rivalCell, h: rivalRowH})
	}
	return list
}

func (g *Game) updateRival() {
	v := &g.rivalView
	hit := -1
	v.focus, hit = g.navigate(g.rivalButtons(), v.focus)
	if hit < 0 {
		if g.leaving() {
			g.closeRival()
		}
		return
	}
	g.sound.blipAccept()
	switch {
	case hit < rvRandom:
		v.tab = hit
		return
	case hit == rvDone:
		g.closeRival()
		return
	case hit == rvRandom:
		g.set.Rival = ""
	default:
		name := v.shown()[hit-rvTeams].Name
		if name == g.set.Rival { // seçili takıma yeniden basmak onaylar
			g.closeRival()
			return
		}
		g.set.Rival = name
	}
	g.saveSettings()
}

func (g *Game) closeRival() {
	g.screen, g.setup.focus = setupScreen, setupStart
}

func (g *Game) drawRival(c canvas) {
	v := &g.rivalView
	c.dim()
	c.text("RAKİBİNİ SEÇ", 40, 44, 42, text.AlignStart, white)
	list := g.rivalButtons()
	for i := range team.KindCount {
		g.drawTab(c, list[i], 22, i == v.tab, i == v.focus)
	}
	teams := v.shown()
	for i, r := range teams {
		b := list[rvTeams+i]
		back, main, sub := panelBack, white, muted
		if r.Name == g.set.Rival {
			back, main, sub = gold, ink, ink
		}
		c.rect(b.x, b.y, b.w, b.h, back)
		c.emblem(v.picture(r), b.x+16, b.y+27, 72)
		c.fit(r.Name, b.x+102, b.y+50, 22, b.w-112, text.AlignStart, main)
		note := "Güç " + itoa(r.Strength())
		if !r.Real() {
			note = "Güç: zorluğa göre"
		}
		c.text(note, b.x+102, b.y+78, 16, text.AlignStart, sub)
		if g.lit(rvTeams+i, v.focus) {
			c.frame(b.x+1.5, b.y+1.5, b.w-3, b.h-3, 3, white)
		}
	}
	g.drawTab(c, list[rvRandom], 22, g.set.Rival == "", v.focus == rvRandom)
	list[rvDone].draw(c, 24, v.focus == rvDone || g.touch.active)

	c.rect(rivalX, rivalTop, rivalW, 460, panelBack)
	r, ok := team.FindRival(g.set.Rival)
	if i := v.focus - rvTeams; i >= 0 && i < len(teams) && !g.touch.active {
		r, ok = teams[i], true // gezilen takım, seçmeden önce tanınsın
	}
	const mid = rivalX + rivalW/2
	if !ok {
		c.icon(iconShuffle, mid, 250, 90, gold)
		c.text("Rastgele", mid, 340, 32, text.AlignCenter, white)
		c.text("Her maçta, formanla karışmayan\nbaşka bir takımla oynarsın.", mid, 390, 17, text.AlignCenter, muted)
		return
	}
	c.fit(r.Name, mid, rivalTop+32, 30, rivalW-30, text.AlignCenter, gold)
	for i, p := range r.Cards[:sim.TeamSize] {
		if !r.Real() {
			p = stranger(i)
			p.Role = team.RoleAt(sim.Diamond, i)
		}
		c.figure(rivalX+48+float64(i)*66, rivalTop+158, 2, cardLook(p, r.Kit))
	}
	if !r.Real() {
		c.text("Uydurma bir takım: oyuncuların adı\nyoktur, gücü yalnızca zorluk belirler.", mid, rivalTop+230, 17, text.AlignCenter, muted)
		return
	}
	for i, p := range r.Cards {
		y, clr := rivalTop+194+float64(i)*38, white
		if i >= sim.TeamSize { // altı ve yedi kişilik maçta oynarlar
			clr = muted
		}
		c.text(roleShort[p.Role], rivalX+20, y, 14, text.AlignStart, gold)
		c.fit(p.Name, rivalX+66, y, 20, 230, text.AlignStart, clr)
		c.text(itoa(p.Overall()), rivalX+rivalW-20, y, 20, text.AlignEnd, clr)
	}
}
