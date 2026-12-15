package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
)

// pen eşyayı döndürüp büyüterek çizer; ölçüler eşyanın merkezine göredir ve
// eşya kabaca -12..12 arasına sığar.
type pen struct {
	c            canvas
	x, y, k      float64
	sine, cosine float64
}

func (p pen) at(dx, dy float64) (float64, float64) {
	return p.x + p.k*(dx*p.cosine-dy*p.sine), p.y + p.k*(dx*p.sine+dy*p.cosine)
}

func (p pen) dot(dx, dy, r float64, clr color.Color) {
	x, y := p.at(dx, dy)
	p.c.circle(x, y, r*p.k, clr)
}

func (p pen) bar(x0, y0, x1, y1, w float64, clr color.Color) {
	ax, ay := p.at(x0, y0)
	bx, by := p.at(x1, y1)
	p.c.capsule(ax, ay, bx, by, w*p.k, clr)
}

// ball koyu kenarlı yuvarlaktır.
func (p pen) ball(dx, dy, r float64, clr color.NRGBA) {
	p.dot(dx, dy, r+1, darker(clr))
	p.dot(dx, dy, r, clr)
}

// rod koyu kenarlı çubuktur.
func (p pen) rod(x0, y0, x1, y1, w float64, clr color.NRGBA) {
	p.bar(x0, y0, x1, y1, w+2, darker(clr))
	p.bar(x0, y0, x1, y1, w, clr)
}

// arc merkezi dx,dy olan yaydır; açılar radyandır.
func (p pen) arc(dx, dy, r, from, to, w float64, clr color.Color) {
	n := int(math.Ceil((to - from) / 0.45))
	step := (to - from) / float64(n)
	for i := range n {
		s0, c0 := math.Sincos(from + float64(i)*step)
		s1, c1 := math.Sincos(from + float64(i+1)*step)
		p.bar(dx+r*c0, dy+r*s0, dx+r*c1, dy+r*s1, w, clr)
	}
}

var (
	tomatoRed = color.NRGBA{222, 52, 40, 255}
	leafGreen = color.NRGBA{60, 150, 60, 255}
	lettuce   = color.NRGBA{164, 220, 110, 255}
	eggShell  = color.NRGBA{250, 240, 222, 255}
	yolk      = color.NRGBA{250, 186, 40, 255}
	peel      = color.NRGBA{255, 222, 60, 255}
	peelTip   = color.NRGBA{120, 84, 30, 255}
	rubber    = color.NRGBA{60, 120, 220, 255}
	beak      = color.NRGBA{240, 120, 30, 255}
	pink      = color.NRGBA{255, 150, 190, 255}
	crust     = color.NRGBA{214, 146, 66, 255}
	wood      = color.NRGBA{160, 98, 48, 255}
	steel     = color.NRGBA{150, 160, 172, 255}
	iron      = color.NRGBA{84, 92, 106, 255}
	ice       = color.NRGBA{226, 242, 255, 255}
	water     = color.NRGBA{80, 170, 250, 255}
	violet    = color.NRGBA{150, 90, 210, 255}
	coal      = color.NRGBA{44, 48, 58, 255}
)

// itemLook eşyanın adı ve görünüşüdür. wet ve mid dağılan eşyanın yerdeki
// lekesinin dış ve iç rengidir.
type itemLook struct {
	name     string
	draw     func(pen)
	wet, mid color.NRGBA
}

var itemLooks = [sim.ItemKinds]itemLook{
	sim.Tomato: {name: "Domates", draw: func(p pen) {
		p.ball(0, 0, 7, tomatoRed)
		p.bar(-3, -5, 3, -5, 2, leafGreen)
		p.bar(0, -8, 0, -4, 2, leafGreen)
	}, wet: tomatoRed, mid: darker(tomatoRed)},
	sim.Egg: {name: "Yumurta", draw: func(p pen) {
		p.bar(0, -2, 0, 2, 11, muted)
		p.bar(0, -2, 0, 2, 9.5, eggShell)
	}, wet: eggShell, mid: yolk},
	sim.Pie: {name: "Yaş pasta", draw: func(p pen) {
		p.ball(0, 0, 10, crust)
		p.dot(0, 0, 8, eggShell)
		for i := range 6 {
			s, o := math.Sincos(float64(i) * math.Pi / 3)
			p.dot(6.5*o, 6.5*s, 2.2, pink)
		}
		p.ball(0, 0, 2.4, tomatoRed)
	}, wet: eggShell, mid: pink},
	sim.Watermelon: {name: "Karpuz", draw: func(p pen) {
		p.rod(-3, 0, 3, 0, 17, leafGreen)
		for _, x := range []float64{-6, 0, 6} {
			p.bar(x, -5, x+1.5, 0, 2, darker(leafGreen))
			p.bar(x+1.5, 0, x, 5, 2, darker(leafGreen))
		}
	}, wet: tomatoRed, mid: leafGreen},
	sim.Orange: {name: "Portakal", draw: func(p pen) {
		p.ball(0, 0, 7.5, beak)
		p.dot(-2.5, -2.5, 1.8, yolk)
		p.bar(1, -8, 5, -9, 2.6, leafGreen)
	}, wet: beak, mid: yolk},
	sim.IceCream: {name: "Dondurma", draw: func(p pen) {
		for i := range 5 { // daralan külah
			y := 1 + float64(i)*2.4
			p.bar(-4.4+float64(i)*1.05, y, 4.4-float64(i)*1.05, y, 3, crust)
		}
		p.ball(-3.4, -3, 4.4, pink)
		p.ball(3.4, -3, 4.4, eggShell)
		p.ball(0, -8, 4.2, peelTip)
	}, wet: pink, mid: eggShell},
	sim.Snowball: {name: "Kartopu", draw: func(p pen) {
		p.dot(0, 0, 8.6, water)
		p.dot(0, 0, 7.8, ice)
		p.dot(-2.5, -2.5, 2.6, white)
	}, wet: ice, mid: white},
	sim.WaterBalloon: {name: "Su balonu", draw: func(p pen) {
		p.ball(0, 1, 8, water)
		p.ball(0, -8.5, 1.8, water)
		p.bar(-4, -2, -3, -4, 2.2, ice)
	}, wet: water, mid: ice},
	sim.Cabbage: {name: "Lahana", draw: func(p pen) {
		p.ball(0, 0, 9, leafGreen)
		p.dot(-1, -1, 7.2, lettuce)
		p.bar(0, 7, 0, -5, 1.6, white)
		p.bar(0, 2, -5, -2, 1.2, white)
		p.bar(0, 2, 5, -2, 1.2, white)
	}},
	sim.Pizza: {name: "Pizza", draw: func(p pen) {
		for i := range 6 { // üçgen dilim
			y := -6 + float64(i)*3
			w := 8 - float64(i)*1.5
			p.bar(-w, y, w, y, 4, yolk)
		}
		p.rod(-8.5, -8, 8.5, -8, 3.6, crust)
		p.dot(-3.5, -3, 2.2, tomatoRed)
		p.dot(3.5, -2, 2.2, tomatoRed)
		p.dot(0, 3.5, 2, tomatoRed)
	}},
	sim.Simit: {name: "Simit", draw: func(p pen) {
		p.arc(0, 0, 7, 0, 2*math.Pi, 6, darker(wood))
		p.arc(0, 0, 7, 0, 2*math.Pi, 4.4, crust)
		for i := range 9 {
			s, o := math.Sincos(float64(i) * 0.7)
			p.dot((6+float64(i%2)*2)*o, (6+float64(i%2)*2)*s, 0.8, eggShell)
		}
	}},
	sim.Burger: {name: "Hamburger", draw: func(p pen) {
		p.rod(-6, -4, 6, -4, 8, crust)
		p.bar(-8, 1, 8, 1, 2.6, lettuce)
		p.bar(-7.5, 3, 7.5, 3, 3, peelTip)
		p.rod(-6.5, 6.5, 6.5, 6.5, 4, crust)
		p.dot(-4, -6, 0.8, eggShell)
		p.dot(0, -5, 0.8, eggShell)
		p.dot(4, -6, 0.8, eggShell)
	}},
	sim.Corn: {name: "Mısır", draw: func(p pen) {
		p.rod(0, -7, 0, 4, 8, peel)
		for i := range 5 {
			p.bar(-2, -8+float64(i)*2.8, 2, -8+float64(i)*2.8, 0.9, yolk)
		}
		p.rod(-3, 9, -6, -1, 3.4, leafGreen)
		p.rod(3, 9, 6, -1, 3.4, leafGreen)
	}},
	sim.Fish: {name: "Balık", draw: func(p pen) {
		p.rod(7, 0, 11, -5, 3, steel)
		p.rod(7, 0, 11, 5, 3, steel)
		p.rod(-5, 0, 3, 0, 9, steel)
		p.bar(-4, 2.5, 3, 2.5, 2, ice)
		p.dot(-6, -1.5, 1.7, white)
		p.dot(-6, -1.5, 0.9, ink)
	}},
	sim.Banana: {name: "Muz", draw: func(p pen) {
		p.arc(0, -5, 8, 0.45, 2.65, 5, peel)
		p.dot(7.4, -1.6, 1.8, peelTip)
	}},
	sim.Soap: {name: "Sabun", draw: func(p pen) {
		p.rod(-5, 1, 5, 1, 10, pink)
		p.bar(-4, 0, 4, 0, 1.6, white)
		p.dot(-7, -6, 2.6, ice)
		p.dot(-2, -8, 1.8, ice)
		p.dot(6, -7, 2.2, ice)
	}},
	sim.Butter: {name: "Tereyağı", draw: func(p pen) {
		p.rod(-7, 3, 7, 3, 5, ice)
		p.rod(-4.5, -1, 4.5, -1, 8, peel)
		p.bar(1, -4, 1, 2, 1, yolk)
	}},
	sim.Skateboard: {name: "Kaykay", draw: func(p pen) {
		for _, x := range []float64{-6, 6} {
			p.bar(x, -5.5, x, 5.5, 3, ink)
		}
		p.rod(-9, 0, 9, 0, 7, violet)
		p.bar(-4, 0, 4, 0, 1.8, peel)
	}},
	sim.Marbles: {name: "Misket", draw: func(p pen) {
		for i, clr := range []color.NRGBA{water, tomatoRed, leafGreen, violet, yolk} {
			s, o := math.Sincos(float64(i) * 1.257)
			p.ball(7*o, 7*s, 3, clr)
			p.dot(7*o-1, 7*s-1, 1, white)
		}
	}},
	sim.Slipper: {name: "Terlik", draw: func(p pen) {
		p.bar(-7, 0, 7, 0, 10, ink)
		p.bar(-7, 0, 7, 0, 8, rubber)
		p.bar(1, -3.5, 3, 3.5, 3.4, white)
	}},
	sim.Boot: {name: "Bot", draw: func(p pen) {
		p.rod(-4, -8, -4, 3, 7, wood)
		p.rod(-4, 4, 6, 4, 6, wood)
		p.bar(-6, 8, 8, 8, 2.4, ink)
		p.bar(-3, -4, 0, -4, 1.4, peel)
		p.bar(-3, -1, 0, -1, 1.4, peel)
	}},
	sim.Sock: {name: "Kokmuş çorap", draw: func(p pen) {
		p.rod(-3, -8, -3, 3, 6, lettuce)
		p.rod(-3, 4, 5, 6, 6, lettuce)
		p.bar(-5, -5, -1, -5, 1.8, violet)
		p.bar(-5, -1, -1, -1, 1.8, violet)
		for i := range 2 { // koku
			x := 4 + float64(i)*4.5
			p.bar(x, -8, x+1.5, -5, 1.2, leafGreen)
			p.bar(x+1.5, -5, x, -2, 1.2, leafGreen)
		}
	}},
	sim.Cap: {name: "Şapka", draw: func(p pen) {
		p.rod(0, 4, 10, 4, 3, darker(rubber))
		p.ball(-2, 0, 7, rubber)
		p.bar(-8, 4.5, 5, 4.5, 3, rubber)
		p.dot(-2, -7, 1.4, white)
	}},
	sim.Paper: {name: "Tuvalet kâğıdı", draw: func(p pen) {
		p.bar(2, 4, 13, 8, 5, white)
		p.dot(0, 0, 7.5, muted)
		p.dot(0, 0, 6.5, white)
		p.dot(0, 0, 2.4, peelTip)
	}},
	sim.Pillow: {name: "Yastık", draw: func(p pen) {
		for _, x := range []float64{-8, 8} {
			p.ball(x, -5, 2.4, ice)
			p.ball(x, 5, 2.4, ice)
		}
		p.rod(-5, 0, 5, 0, 12, ice)
		p.bar(-5, -2, 5, -2, 1.6, water)
		p.bar(-5, 2, 5, 2, 1.6, water)
	}},
	sim.Teddy: {name: "Oyuncak ayı", draw: func(p pen) {
		for _, x := range []float64{-1, 1} {
			p.ball(x*5, -9, 2.4, crust)
			p.ball(x*6, 4, 2.6, crust)
		}
		p.ball(0, 5, 6, crust)
		p.ball(0, -4.5, 5.8, crust)
		p.dot(0, -3, 2.4, eggShell)
		p.dot(0, -3.6, 1, ink)
		p.dot(-2.4, -6, 0.9, ink)
		p.dot(2.4, -6, 0.9, ink)
	}},
	sim.Duck: {name: "Plastik ördek", draw: func(p pen) {
		p.dot(0, 2, 7.5, ink)
		p.dot(0, 2, 6.5, peel)
		p.dot(4, -5, 4.6, peel)
		p.bar(8, -4.5, 10, -4.5, 2.4, beak)
		p.dot(5, -6, 1, ink)
	}},
	sim.Chicken: {name: "Plastik tavuk", draw: func(p pen) {
		p.bar(-2, 6, -3, 11, 1.8, beak)
		p.bar(2, 6, 3, 11, 1.8, beak)
		p.rod(0, 2, 0, 4, 9, eggShell)
		p.rod(0, -8, 0, 0, 4.6, eggShell)
		p.bar(-1.5, -11, 1.5, -11, 2.6, tomatoRed)
		p.bar(2.5, -8, 5, -8, 2, beak)
		p.dot(0.8, -9, 0.8, ink)
	}},
	sim.Phone: {name: "Telefon", draw: func(p pen) {
		p.bar(-1.5, -7, -1.5, 7, 7, steel)
		p.bar(1.5, -7, 1.5, 7, 7, steel)
		p.bar(-1, -6, -1, 6, 6, coal)
		p.bar(1, -6, 1, 6, 6, coal)
		p.bar(0, -5, 0, 3, 5, water)
		p.dot(0, 8, 1.2, white)
	}},
	sim.Umbrella: {name: "Şemsiye", draw: func(p pen) {
		p.bar(0, -4, 0, 9, 1.8, wood)
		p.arc(2, 9, 2, 0, math.Pi, 1.8, wood)
		for i := range 5 { // kubbe
			y := -9 + float64(i)*1.8
			w := math.Sqrt(math.Max(0, 100-math.Pow(y, 2)*1.15))
			p.bar(-w, y, w, y, 2.4, violet)
		}
		for _, x := range []float64{-6, 0, 6} {
			p.bar(x*0.4, -8, x, -2, 1.2, pink)
		}
	}},
	sim.Vuvuzela: {name: "Vuvuzela", draw: func(p pen) {
		p.rod(-10, 0, 4, 0, 2.6, beak)
		p.rod(2, 0, 7, 0, 5, beak)
		p.rod(9, -4, 9, 4, 3, beak)
		p.bar(-10, 0, -8, 0, 2.6, peel)
	}},
	sim.Guitar: {name: "Gitar", draw: func(p pen) {
		p.rod(0, 0, 11, 0, 2.6, peelTip)
		p.ball(-1.5, 0, 4.6, crust)
		p.ball(-7, 0, 6, crust)
		p.dot(-3, 0, 2, ink)
		p.bar(-8, 0, 10, 0, 0.7, white)
		p.bar(11, -2, 11, 2, 2, ink)
	}},
	sim.Bucket: {name: "Kova", draw: func(p pen) {
		p.arc(0, -5, 7.5, math.Pi, 2*math.Pi, 1.4, steel)
		for i := range 6 {
			y := -4 + float64(i)*2.4
			w := 7.5 - float64(i)*0.6
			p.bar(-w, y, w, y, 3, darker(rubber))
			p.bar(-w+1, y, w-1, y, 2.8, rubber)
		}
		p.bar(-7.5, -5, 7.5, -5, 2.6, ice)
	}},
	sim.Pan: {name: "Tava", draw: func(p pen) {
		p.rod(5, 0, 12, 0, 2.8, peelTip)
		p.dot(-3, 0, 8.5, steel)
		p.dot(-3, 0, 7, coal)
		p.dot(-4, 0, 3.6, white)
		p.dot(-4, 0, 1.6, yolk)
	}},
	sim.Plunger: {name: "Lavabo pompası", draw: func(p pen) {
		p.rod(0, -11, 0, 3, 2.4, crust)
		p.rod(-3, 4, 3, 4, 5, tomatoRed)
		p.rod(-6, 8, 6, 8, 3.4, tomatoRed)
	}},
	sim.ToiletSeat: {name: "Klozet kapağı", draw: func(p pen) {
		p.arc(0, 1, 7.5, 0, 2*math.Pi, 5.4, steel)
		p.arc(0, 1, 7.5, 0, 2*math.Pi, 4, white)
		p.bar(-4, -8.5, 4, -8.5, 3.4, steel)
	}},
	sim.Chair: {name: "Sandalye", draw: func(p pen) {
		p.bar(-5, 2, -6, 11, 2.2, ice)
		p.bar(5, 2, 6, 11, 2.2, ice)
		p.rod(-5, -10, -5, 1, 2, ice)
		p.rod(5, -10, 5, 1, 2, ice)
		for _, y := range []float64{-10, -6.5, -3} {
			p.rod(-5, y, 5, y, 1.4, ice)
		}
		p.rod(-6, 2, 6, 2, 3.4, ice)
	}},
	sim.Cactus: {name: "Kaktüs", draw: func(p pen) {
		green := leafGreen
		p.rod(-6, -4, -6, 0, 3, green)
		p.rod(-6, 0, 0, 1, 3, green)
		p.rod(6, -6, 6, -2, 3, green)
		p.rod(6, -2, 0, -1, 3, green)
		p.rod(0, -8, 0, 5, 6, green)
		for _, d := range [][2]float64{{-1, -7}, {1.4, -4}, {-1, -1}, {1.2, 2}, {-6, -3}, {6, -5}} {
			p.dot(d[0], d[1], 0.8, white)
		}
		p.rod(-4, 8, 4, 8, 5, beak)
		p.dot(0, -11, 2, pink)
	}},
	sim.Bowling: {name: "Bovling topu", draw: func(p pen) {
		p.ball(0, 0, 9.5, violet)
		p.dot(-3, -4, 1.5, ink)
		p.dot(1, -5, 1.5, ink)
		p.dot(-0.5, -1, 1.5, ink)
		p.dot(4.5, 3.5, 1.8, pink)
	}},
	sim.Anvil: {name: "Örs", draw: func(p pen) {
		p.rod(-10, -5, 8, -5, 5, iron)
		p.rod(-7, 7, 7, 7, 4.4, iron)
		p.rod(0, -4, 0, 6, 7, iron)
		p.bar(-9, -5, 7, -5, 4, iron)
		p.bar(-9, -6.5, 8, -6.5, 1.2, steel)
	}},
}

// item eşyayı a açısında dönmüş olarak çizer; k büyüklük çarpanıdır.
func (c canvas) item(kind sim.ItemKind, x, y, a, k float64) {
	if draw := itemLooks[kind].draw; draw != nil {
		sin, cos := math.Sincos(a)
		draw(pen{c, x, y, k, sin, cos})
	}
}

// pickNote seçeneğin en belirgin etkisidir.
func pickNote(k sim.ItemKind) string {
	if e, ok := eventLooks[k]; ok {
		return e.note
	}
	switch s := sim.ItemStats[k]; {
	case s.Slick:
		return "Kaydırır"
	case s.Hurt >= 0.5:
		return "Sakatlar"
	case s.Down >= 2:
		return "Bayıltır"
	case s.Reach >= 1.4:
		return "Geniş alan"
	case s.Down <= 0.8:
		return "Hafif"
	}
	return "Devirir"
}

func seconds(v float64) string {
	tenths := int(math.Round(v * 10))
	if tenths%10 == 0 {
		return fmt.Sprintf("%d sn", tenths/10)
	}
	return fmt.Sprintf("%d,%d sn", tenths/10, tenths%10)
}

// Düğme sırası: önce alttakiler, sonra seçenekler (picks sırasıyla).
const (
	itemsDone = iota
	itemsAll
	itemsNone
	itemsMix
	itemsList

	itemsCols         = 9
	itemCell, itemGap = 126.0, 8.0
	itemRowH          = 96.0
	mixSize           = 10 // "Rastgele" düğmesinin seçtiği eşya sayısı

	hoverWait = 12 // tanıtım açılmadan önce üstünde beklenen süre (kare)
	holdWait  = 24 // dokunmatikte basılı tutma süresi
)

// picks seçilebilenlerdir: köpek, taraftar gibi olaylar ve bütün eşyalar.
var picks = sim.Picks()

// itemsView trol modunda neler olacağını seçme ekranının durumudur.
type itemsView struct {
	focus int
	hot   int // tanıtımı istenen düğme, yoksa -1
	age   int // ne zamandır isteniyor
	held  int // parmağın bastığı düğme, yoksa -1
	show  preview
}

func itemButtons() []button {
	const y, h = 644.0, 62.0
	list := []button{
		{890, y, 350, h, iconDone, "Tamam"},
		{40, y, 270, h, iconParty, "Hepsi"},
		{318, y, 270, h, iconTrash, "Hiçbiri"},
		{596, y, 286, h, iconShuffle, fmt.Sprintf("Rastgele %d eşya", mixSize)},
	}
	for i := range picks {
		list = append(list, button{x: 40 + float64(i%itemsCols)*(itemCell+itemGap), y: 80 + float64(i/itemsCols)*(itemRowH+itemGap), w: itemCell, h: itemRowH})
	}
	return list
}

func (g *Game) openItems() {
	g.screen, g.itemsView = itemsScreen, itemsView{focus: itemsDone, hot: -1, held: -1}
}

func (g *Game) closeItems() { g.screen, g.setup.focus = setupScreen, setupItems }

// setCrazy trol modunu açar ya da kapatır. Seçim kapalıyken de ayrıca
// hatırlanır; kuralların içinde kalsa sakin ayarlar birbirine eşit olmazdı.
func (g *Game) setCrazy(on bool) {
	g.set.Rules.Crazy, g.set.Rules.Banned, g.set.Rules.Wait = on, g.set.Banned, g.set.Wait
	g.set.Rules.Repair() // kapalıyken ikisini de siler
}

func (g *Game) updateItems() {
	v, list := &g.itemsView, itemButtons()
	v.show.step()
	if g.touch.active && v.show.kind != sim.NoItem && g.mouse.click { // dokunuş pencereyi kapatır
		v.show.kind, v.hot, v.held = sim.NoItem, -1, -1
		return
	}
	before, hit := v.focus, -1
	v.focus, hit = g.navigate(list, v.focus)
	g.updatePreview(list, before, hit)
	if hit < 0 {
		if g.leaving() {
			g.closeItems()
		}
		return
	}
	g.sound.blipAccept()
	banned := g.set.Rules.Banned
	switch hit {
	case itemsDone:
		g.closeItems()
		return
	case itemsAll:
		banned = 0
	case itemsNone:
		banned = sim.AllPicks
	case itemsMix: // köpek, taraftar gibi olaylar olduğu gibi kalır
		banned |= sim.AllItems
		for _, i := range rand.Perm(int(sim.ItemKinds - sim.Tomato))[:mixSize] {
			banned &^= 1 << (int(sim.Tomato) + i)
		}
	default:
		banned ^= 1 << picks[hit-itemsList]
	}
	g.setBanned(banned)
}

func (g *Game) setBanned(banned uint64) {
	g.set.Rules.Banned, g.set.Banned = banned, banned
	g.saveSettings()
}

// updatePreview tanıtım penceresini açıp kapatır: farede üstünde durunca,
// klavye ve kolda üstüne gelince, dokunmatikte basılı tutunca açılır.
func (g *Game) updatePreview(list []button, before, hit int) {
	v := &g.itemsView
	if g.touch.active {
		if hit >= itemsList {
			v.held, v.age = hit, 0
		} else if v.held >= 0 && (!g.mouse.down || g.mouse.over(list) != v.held) {
			v.held = -1
		}
		if v.held < 0 {
			return
		}
		if v.age++; v.age == holdWait {
			kind := picks[v.held-itemsList]
			g.setBanned(g.set.Rules.Banned ^ 1<<kind) // basış seçimi değiştirmişti: geri al
			v.hot, v.held = v.held, -1
			v.show.open(g, kind)
		}
		return
	}
	hot := v.hot
	if g.mouse.moved {
		hot = g.mouse.over(list)
	} else if v.focus != before {
		hot = v.focus
	}
	if v.age++; hot != v.hot {
		v.hot, v.age = hot, 0
	}
	switch {
	case v.hot < itemsList:
		v.show.kind = sim.NoItem
	case v.show.kind == picks[v.hot-itemsList]:
	case v.age >= hoverWait:
		v.show.open(g, picks[v.hot-itemsList])
	}
}

// picksText açık seçenek sayısının yazısıdır.
func picksText(r sim.Rules) string {
	if n := r.PickCount(); n > 0 {
		return fmt.Sprintf("%d / %d", n, len(picks))
	}
	return "yok"
}

func (g *Game) drawItems(c canvas) {
	v, r := &g.itemsView, &g.set.Rules
	c.dim()
	c.text("TROL MODUNDA NELER OLSUN?", 40, 42, 36, text.AlignStart, white)
	c.text("Açık: "+picksText(*r), 1240, 42, 26, text.AlignEnd, gold)
	list := itemButtons()
	for i, kind := range picks {
		b := list[itemsList+i]
		on, mid := r.Allows(kind), b.x+b.w/2
		back, name := panelBack, muted
		if on {
			back, name = buttonBack, white
		}
		c.rect(b.x, b.y, b.w, b.h, back)
		g.drawPick(c, kind, mid, b.y+33, 1.9)
		c.fit(pickName(kind), mid, b.y+67, 16, b.w-10, text.AlignCenter, name)
		c.fit(pickNote(kind), mid, b.y+85, 12, b.w-10, text.AlignCenter, muted)
		if on {
			c.frame(b.x+1, b.y+1, b.w-2, b.h-2, 2, gold)
			c.icon(iconDone, b.x+b.w-14, b.y+14, 18, gold)
		} else {
			c.rect(b.x, b.y, b.w, b.h, itemOff)
		}
		if g.lit(itemsList+i, v.focus) {
			c.frame(b.x+1.5, b.y+1.5, b.w-3, b.h-3, 4, white)
		}
	}
	line := "Üstünde bekle: ne yaptığını izle.   Bas: aç ya da kapat."
	if g.touch.active {
		line = "Basılı tut: ne yaptığını izle.   Dokun: aç ya da kapat."
	}
	if r.PickCount() == 0 {
		line = "Hiçbiri açık değil: taraftarlar yalnızca sevinir ya da kızar."
	}
	c.text(line, designW/2, 622, 18, text.AlignCenter, white)
	for i, b := range list[:itemsList] {
		b.draw(c, 24, g.lit(i, v.focus) || i == itemsDone && g.touch.active)
	}
	if v.show.kind != sim.NoItem {
		v.show.draw(c, list[v.hot])
	}
}

// itemOff kapalı seçeneği karartır.
var itemOff = color.NRGBA{12, 28, 20, 165}
