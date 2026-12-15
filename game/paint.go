package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/team"
)

type paintTab int

const (
	logoTab paintTab = iota
	flagTab
	kitTab
)

type paintTool int

const (
	penTool paintTool = iota
	eraseTool
	fillTool
)

const undoMax = 40

// paintView çizim ekranının durumudur.
type paintView struct {
	tab    paintTab
	tool   paintTool
	color  int
	brush  int // fırçanın kare sayısı
	mirror bool
	part   int // forma sekmesinde rengi değişen bölüm
	next   [2]int
	undo   [2][]team.Art

	drawing bool
	last    [2]int
	image   *ebiten.Image // çizilen resmin ekrandaki hali
	dirty   bool
}

func (g *Game) openPaint() {
	g.paint = paintView{color: g.club.Kit.Main, brush: 1, dirty: true}
	g.openClub(paintScreen)
}

// art açık sekmenin çizimidir; forma sekmesinde nil.
func (g *Game) art() *team.Art {
	switch g.paint.tab {
	case logoTab:
		return &g.club.Logo
	case flagTab:
		return &g.club.Flag
	}
	return nil
}

// easel tuvalin ekrandaki yeri ve bir karenin boyudur.
func (t paintTab) easel() (x, y, cell float64) {
	if t == flagTab {
		return 350, 190, 20
	}
	return 400, 144, 21
}

// Düğme listesinin sırası: sekmeler, geri, renkler, sonra sekmeye özgü olanlar.
const (
	pnTabs   = 0
	pnBack   = 3
	pnColors = 4
)

var pnTools = pnColors + len(team.Palette) - 1

// Çizim araçları (pnTools'tan sonra).
const (
	toolPen = iota
	toolErase
	toolFill
	toolBrush
	toolMirror
	toolUndo
	toolClear
	toolTemplate
)

// Forma bölümleri.
const (
	partMain = iota
	partTrim
	partKeeper
	partPattern
)

func (g *Game) paintButtons() []button {
	p := &g.paint
	list := []button{
		{280, 70, 200, 52, iconImage, "Logo"},
		{490, 70, 200, 52, iconFlag, "Bayrak"},
		{700, 70, 200, 52, iconShirt, "Forma"},
		{40, 644, 200, 60, iconDone, "Bitti"},
	}
	for i := range len(team.Palette) - 1 {
		list = append(list, button{x: 1060 + float64(i%2)*84, y: 120 + float64(i/2)*62, w: 76, h: 54})
	}
	if p.tab == kitTab {
		k := g.club.Kit
		names := []string{"Ana renk", "İkinci renk", "Kaleci", "Desen: " + team.PatternNames[k.Pattern]}
		for i, s := range names {
			list = append(list, button{60, 170 + float64(i)*84, 300, 70, "", s})
		}
		return list
	}
	mirror := "Ayna: kapalı"
	if p.mirror {
		mirror = "Ayna: açık"
	}
	for i, s := range []sign{
		toolPen: {iconPencil, "Kalem"}, toolErase: {iconEraser, "Silgi"}, toolFill: {iconFill, "Doldur"},
		toolBrush: {iconSize, "Fırça: " + itoa(p.brush)}, toolMirror: {iconMirror, mirror}, toolUndo: {iconUndo, "Geri al"},
		toolClear: {iconTrash, "Temizle"}, toolTemplate: {iconShuffle, "Hazır çizim"},
	} {
		list = append(list, button{40, 130 + float64(i)*62, 240, 54, s.icon, s.label})
	}
	return list
}

// remember geri almak için çizimin şimdiki halini saklar.
func (g *Game) remember() {
	u := &g.paint.undo[g.paint.tab]
	if *u = append(*u, g.art().Clone()); len(*u) > undoMax {
		*u = (*u)[1:]
	}
}

func (g *Game) updatePaint() {
	v, p := &g.clubView, &g.paint
	if p.tab != kitTab && g.stroke() {
		return
	}
	hit := -1
	v.focus, hit = g.navigate(g.paintButtons(), v.focus)
	undo := p.tab != kitTab && ebiten.IsKeyPressed(ebiten.KeyControl) && inpututil.IsKeyJustPressed(ebiten.KeyZ)
	switch {
	case undo:
		hit = pnTools + toolUndo
	case hit < 0:
		if g.leaving() {
			g.openClub(clubScreen)
		}
		return
	}
	g.sound.blipMove()
	switch {
	case hit < pnBack:
		p.tab, p.dirty = paintTab(hit-pnTabs), true
	case hit == pnBack:
		g.openClub(clubScreen)
	case hit < pnTools:
		p.color = hit - pnColors + 1
		if p.tab == kitTab {
			g.dye()
		} else if p.tool == eraseTool { // renk seçen çizmek istiyordur
			p.tool = penTool
		}
	case p.tab == kitTab:
		if hit -= pnTools; hit == partPattern {
			g.club.Kit.Pattern = (g.club.Kit.Pattern + 1) % team.PatternCount
			g.clubChanged()
		} else {
			p.part = hit
		}
	default:
		g.useTool(hit - pnTools)
	}
}

func (g *Game) dye() {
	k := &g.club.Kit
	*[]*int{partMain: &k.Main, partTrim: &k.Trim, partKeeper: &k.Keeper}[g.paint.part] = g.paint.color
	g.clubChanged()
}

func (g *Game) useTool(tool int) {
	p := &g.paint
	switch tool {
	case toolPen, toolErase, toolFill:
		p.tool = paintTool(tool)
		return
	case toolBrush:
		p.brush = p.brush%3 + 1
		return
	case toolMirror:
		p.mirror = !p.mirror
		return
	case toolUndo:
		u := &p.undo[p.tab]
		if len(*u) == 0 {
			return
		}
		*g.art() = (*u)[len(*u)-1]
		*u = (*u)[:len(*u)-1]
	case toolClear:
		g.remember()
		*g.art() = team.NewArt(team.ArtKind(p.tab))
	case toolTemplate:
		g.remember()
		list := team.Templates(team.ArtKind(p.tab), g.club.Kit)
		*g.art() = list[p.next[p.tab]%len(list)]
		p.next[p.tab]++
	}
	p.dirty = true
	g.clubChanged()
}

// cell farenin altındaki karedir; tuvalin dışı da sayılır.
func (g *Game) cell() (x, y int, inside bool) {
	ex, ey, size := g.paint.tab.easel()
	fx, fy := (g.mouse.x-ex)/size, (g.mouse.y-ey)/size
	x, y = int(math.Floor(fx)), int(math.Floor(fy))
	a := g.art()
	return x, y, x >= 0 && y >= 0 && x < a.W && y < a.H
}

// stroke tuvalde süren çizimi ilerletir; çiziyorsa true döner.
func (g *Game) stroke() bool {
	p := &g.paint
	x, y, inside := g.cell()
	clr := byte(p.color)
	if p.tool == eraseTool {
		clr = 0
	}
	if g.mouse.click && inside {
		g.remember()
		p.dirty = true
		if p.tool == fillTool {
			g.art().Fill(x, y, clr)
			if p.mirror {
				g.art().Fill(g.art().W-1-x, y, clr)
			}
			g.clubChanged()
			return true
		}
		p.drawing, p.last = true, [2]int{x, y}
	}
	if !p.drawing {
		return false
	}
	if !g.mouse.down { // bırakınca kaydet
		p.drawing = false
		g.clubChanged()
		return true
	}
	g.art().Line(p.last[0], p.last[1], x, y, p.brush, clr, p.mirror)
	p.last, p.dirty = [2]int{x, y}, true
	return true
}

func (g *Game) drawPaint(c canvas) {
	v, p := &g.clubView, &g.paint
	g.title(c, "ÇİZİM")
	if p.tab == kitTab {
		g.drawKit(c)
	} else {
		g.drawEasel(c)
	}
	for i, b := range g.paintButtons() {
		lit := g.lit(i, v.focus)
		switch {
		case i < pnBack:
			g.drawTab(c, b, 20, paintTab(i-pnTabs) == p.tab, lit)
		case i == pnBack:
			b.draw(c, 22, lit)
		case i < pnTools:
			if n := i - pnColors + 1; n == p.color {
				c.rect(b.x-4, b.y-4, b.w+8, b.h+8, gold)
			} else if lit {
				c.rect(b.x-2, b.y-2, b.w+4, b.h+4, white)
			}
			c.rect(b.x, b.y, b.w, b.h, paletteColor(i-pnColors+1))
			c.frame(b.x, b.y, b.w, b.h, 1.5, touchEdge)
		case p.tab == kitTab:
			part := i - pnTools
			g.drawTab(c, b, 20, part == p.part, lit)
			if part < partPattern {
				k := g.club.Kit
				n := []int{k.Main, k.Trim, k.Keeper}[part]
				c.rect(b.x+b.w+12, b.y, 70, 70, paletteColor(n))
				c.frame(b.x+b.w+12, b.y, 70, 70, 2, touchEdge)
			}
		default:
			tool := i - pnTools
			g.drawTab(c, b, 19, tool == int(p.tool) || tool == toolMirror && p.mirror, lit)
		}
	}
}

func (g *Game) drawEasel(c canvas) {
	p := &g.paint
	a := g.art()
	if p.dirty {
		p.image, p.dirty = artImage(*a), false
	}
	x, y, size := p.tab.easel()
	w, h := float64(a.W)*size, float64(a.H)*size
	c.rect(x-6, y-6, w+12, h+12, gold)
	// Saydam yerler dama deseniyle görünür.
	c.rect(x, y, w, h, muted)
	half := colorCheck
	for cy := range a.H {
		for cx := cy % 2; cx < a.W; cx += 2 {
			c.rect(x+float64(cx)*size, y+float64(cy)*size, size, size, half)
		}
	}
	c.image(p.image, x, y, w, h)
	if p.mirror {
		c.line(x+w/2, y, x+w/2, y+h, 2, touchEdge)
	}
	if cx, cy, inside := g.cell(); inside && !g.touch.active {
		n := 1
		if p.tool != fillTool {
			n = p.brush
		}
		off := (n - 1) / 2
		c.frame(x+float64(cx-off)*size, y+float64(cy-off)*size, size*float64(n), size*float64(n), 2, gold)
	}
	// Maçtaki gerçek boyutunda önizleme
	if p.tab == logoTab {
		c.image(p.image, 950, 150, 48, 48)
	} else {
		c.image(p.image, 965, 560, 60, 40)
	}
	c.text("Basılı tutup sürükle", x+w/2, 682, 16, text.AlignCenter, muted)
}

func (g *Game) drawKit(c canvas) {
	k := g.club.Kit
	c.rect(490, 150, 500, 440, panelBack)
	player := cardLook(g.club.Card(4), k)
	keeper := cardLook(g.club.Card(0), k)
	c.figure(650, 550, 7.4, player)
	c.figure(860, 550, 7.4, keeper)
	if contrast(paletteColor(k.Main), grassA) < 150 {
		c.text("Bu renk çimde zor seçilir", 740, 616, 17, text.AlignCenter, gold)
	}
	c.text("Önce bölümü, sonra rengi seç", 740, 682, 16, text.AlignCenter, muted)
}
