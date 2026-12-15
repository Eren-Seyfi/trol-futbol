package game

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
)

// eventLook eşya olmayan seçeneklerin (köpek, taraftar...) adı, etkisi ve çizimidir.
type eventLook struct {
	name, note string
	size       float64                 // eşyalara göre büyüklüğü
	draw       func(g *Game, c canvas) // çizim (fieldX, fieldY) noktasına ortalanır
}

var eventLooks = map[sim.ItemKind]eventLook{
	sim.DogComes: {"Köpek", "Topu çalar", 0.72, func(g *Game, c canvas) {
		drawPet(c, &sim.Runner{Kind: sim.StrayDog, Vel: sim.Vec{X: 1}}, sim.Vec{X: 1}, g.ticks)
	}},
	sim.CatComes: {"Kedi", "Akıl çeler", 0.9, func(g *Game, c canvas) {
		drawPet(c, &sim.Runner{Kind: sim.StrayCat, Vel: sim.Vec{X: 1}}, sim.Vec{X: 1}, g.ticks)
	}},
	sim.FansInvade: {"Dalan taraftar", "Ortalığı karıştırır", 0.5, func(g *Game, c canvas) {
		g.drawRunner(c, 0, &sim.Runner{Kind: sim.Invader, Team: sim.Home, Vel: sim.Vec{X: 1}}, sim.Vec{X: 1})
	}},
	sim.Tricks: {"Tekme ve çalım", "Hakeme dikkat", 1, func(g *Game, c canvas) {
		c.icon(iconBoots, fieldX, fieldY, 24, gold)
	}},
}

// abouts seçeneklerin tanıtım penceresindeki açıklamasıdır.
var abouts = map[sim.ItemKind]string{
	sim.DogComes:     "İki takımın da köpeği var: topu kapar, rakip kaleye koşup kendi takımına gol atar. Kayarak dalarsan topu kurtarırsın.",
	sim.CatComes:     "İki takımın da kedisi var: yanından geçen rakip durup onu sever ve topu bırakır. Boştaki topa pati atar.",
	sim.FansInvade:   "İki tribünden de dalabilir: topu rakip kaleye vurur, çarptığı rakibi devirir. Sarı yelekli görevli yakalayıp çıkarır.",
	sim.Tricks:       "Top sende değilken rakibe tekme, top sendeyken çalım. Hakem görürse kart çıkar, çalım bazen ters teper.",
	sim.Tomato:       "Tribünün klasiği. Çarpınca ezilir, sahada kırmızı leke bırakır.",
	sim.Egg:          "Kafada kırılır, sarısı çime akar.",
	sim.Pie:          "Kremalı ve büyük: yan yana duran iki oyuncuyu birden bulayabilir.",
	sim.Watermelon:   "Ağır geldiği için uzun süre yatırır, patlayınca yanındakine de sıçrar.",
	sim.Orange:       "Küçük ve sulu. Çabuk toparlanırsın ama arada acıtır.",
	sim.IceCream:     "Üç top, bir külah. Neredeyse hiç sakatlamaz, yalnızca yapış yapış eder.",
	sim.Snowball:     "Soğuk ama yumuşak: oyuncu hemen kalkar.",
	sim.WaterBalloon: "Patlayınca etrafa su saçar. Çok geniş bir alanı ıslatır ama oyuncular çabuk kalkar.",
	sim.Cabbage:      "Domatesten sert, karpuzdan insaflı.",
	sim.Pizza:        "Döne döne gelir. Canı acıtmaz, gururu kırar.",
	sim.Simit:        "Hafif ve susamlı. Oyuncu çabucak ayağa kalkar.",
	sim.Burger:       "Çarpan oyuncu kısa süre yerde kalır, belki bir ısırık alır.",
	sim.Corn:         "Közlenmiş gelir, ucu biraz serttir.",
	sim.Fish:         "Islak bir tokat gibi çarpar, yere serer.",
	sim.Banana:       "Çarpmaz, kabuğu çimde bekler. Üstüne ilk basan kayar.",
	sim.Soap:         "Yerde köpüklü bir tuzak: basan oyuncunun ayağı kayar.",
	sim.Butter:       "Eriyip yayılır, muzdan biraz daha geniş bir alanda kaydırır.",
	sim.Skateboard:   "Üstüne basan istemeden kayar ve sert düşer. Kaygan eşyaların en tehlikelisi.",
	sim.Marbles:      "Etrafa saçılır: yerde en geniş alanı kaplayan tuzak budur.",
	sim.Slipper:      "Anne terliği acımaz: çarpan uzun süre kalkamaz.",
	sim.Boot:         "Ağır bir asker botu: hem yatırır hem de sık sakatlar.",
	sim.Sock:         "Kokusu geniş alana yayılır, yakındaki herkes bayılır. Kimse sakatlanmaz.",
	sim.Cap:          "En zararsızı: oyuncu bir an sendeler, hemen kalkar.",
	sim.Paper:        "Arkasında şerit bırakarak uçar. Hiç sakatlamaz.",
	sim.Pillow:       "Yumuşacık. Düşen oyuncu kısa bir şekerleme yapar.",
	sim.Teddy:        "Sevimli bir saldırı: ne acıtır ne sakatlar.",
	sim.Duck:         "Küvetten kaçmış. Kısa süre yere serer.",
	sim.Chicken:      "Plastik tavuk suratına çarpar, oyuncu yere serilir.",
	sim.Phone:        "Sinirden fırlatılmış. Köşesi denk gelirse sakatlar.",
	sim.Umbrella:     "Açık geldiği için biraz daha geniş bir alana çarpar.",
	sim.Vuvuzela:     "Önce sesi, sonra kendisi gelir.",
	sim.Guitar:       "Solo bitti, gitar sahada: uzun yatırır, sık sakatlar.",
	sim.Bucket:       "Boş bir kova. Kafaya geçerse kalkmak zaman alır.",
	sim.Pan:          "Yumurtası üstünde. Örsten sonra en uzun bayıltanlardan.",
	sim.Plunger:      "Çarptığı oyuncuyu devirir, nereden geldiğini kimse sormaz.",
	sim.ToiletSeat:   "Uçarken iyi döner. Çarptığını bir süre oturtur.",
	sim.Chair:        "Tribünden sökülmüş. Büyük olduğu için kaçması zordur, sakatlama ihtimali yüksek.",
	sim.Cactus:       "Dikenli: yere sermesi kısa sürer ama çoğu zaman sakatlar.",
	sim.Bowling:      "Tam isabet strike! Uzun bayıltır, yarı yarıya sakatlar.",
	sim.Anvil:        "Çizgi filmden düşmüş. En uzun bayıltan ve en çok sakatlayan eşya.",
}

// pickName seçeneğin adıdır.
func pickName(k sim.ItemKind) string {
	if e, ok := eventLooks[k]; ok {
		return e.name
	}
	return itemLooks[k].name
}

// drawPick seçeneğin resmini x, y'ye ortalar; k büyüklük çarpanıdır.
func (g *Game) drawPick(c canvas, kind sim.ItemKind, x, y, k float64) {
	e, ok := eventLooks[kind]
	if !ok {
		c.item(kind, x, y, 0, k)
		return
	}
	k *= e.size
	if kind == sim.FansInvade { // başının üstünde yüz ifadesi de var
		y += 6
	}
	c.ox += (x - fieldX*k) * c.scale
	c.oy += (y - fieldY*k) * c.scale
	c.scale *= k
	e.draw(g, c)
}

// preview seçeneğin ne yaptığını gösteren penceredir. Sahnesi ayrı, sessiz bir
// oyundur: maçta ne çiziliyorsa burada da o çizilir.
type preview struct {
	kind  sim.ItemKind // NoItem: pencere kapalı
	demo  *sim.Demo
	stage *Game
	loop  int
}

func (p *preview) open(g *Game, kind sim.ItemKind) {
	p.kind, p.demo, p.loop = kind, sim.NewDemo(kind), 0
	p.stage = &Game{screen: matchScreen, humans: 1, sides: g.sides, club: g.club, set: defaults, match: p.demo.Match}
}

func (p *preview) step() {
	if p.kind == sim.NoItem {
		return
	}
	p.demo.Step()
	s := p.stage
	if s.match = p.demo.Match; p.demo.Loop != p.loop {
		p.loop, s.crazy = p.demo.Loop, craziness{}
	}
	s.ticks++
	if s.match.Owner >= 0 {
		s.carrier = s.match.Owner
	}
	s.updateCrazy()
	s.crazy.alarm = 0 // büyük uyarı küçük pencereye sığmaz
}

const (
	previewW     = 400.0
	previewPad   = 12.0
	previewStage = 206.0 // sahnenin yüksekliği
)

// height pencerenin yüksekliğidir: olayların altında sayılar yoktur.
func (p *preview) height() float64 {
	if _, event := eventLooks[p.kind]; event {
		return 346
	}
	return 398
}

// place pencereyi düğmenin yanına, onu kapatmayacak biçimde koyar.
func (p *preview) place(b button) button {
	x := b.x + b.w + 10
	if b.x+b.w/2 > designW/2 {
		x = b.x - 10 - previewW
	}
	h := p.height()
	return button{x: x, y: min(max(b.y+b.h/2-h/2, 10), 636-h), w: previewW, h: h}
}

func (p *preview) draw(c canvas, b button) {
	box := p.place(b)
	c.rect(box.x-3, box.y-3, box.w+6, box.h+6, gold)
	c.rect(box.x, box.y, box.w, box.h, ink)

	// Sahne kendi parçasına çizilir, dışına taşan kırpılır.
	x, y, w := box.x+previewPad, box.y+previewPad, box.w-2*previewPad
	x0, y0 := c.xy(x, y)
	x1, y1 := c.xy(x+w, y+previewStage)
	s := c
	s.img = c.img.SubImage(image.Rect(int(x0), int(y0), int(x1), int(y1))).(*ebiten.Image)
	k := w / p.demo.Width
	s.ox += (x + w/2 - (fieldX+p.demo.Focus.X)*k) * c.scale
	s.oy += (y + previewStage/2 - (fieldY+p.demo.Focus.Y)*k) * c.scale
	s.scale *= k
	s.rect(fieldX-200, fieldY-200, sim.FieldW+400, sim.FieldH+400, surround)
	drawPitch(s)
	p.stage.drawActors(s)

	left, at := x+2, y+previewStage+24
	c.fit(pickName(p.kind), left, at, 25, 230, text.AlignStart, gold)
	c.text(pickNote(p.kind), x+w-2, at+1, 16, text.AlignEnd, muted)
	for i, line := range wrap(abouts[p.kind], 16, w-4) {
		c.text(line, left, at+29+float64(i)*21, 16, text.AlignStart, white)
	}
	if _, event := eventLooks[p.kind]; event {
		return
	}
	stat := sim.ItemStats[p.kind]
	area := "normal"
	switch {
	case stat.Reach >= 1.4:
		area = "geniş"
	case stat.Reach > 1:
		area = "orta"
	}
	how := "Çarpınca"
	if stat.Slick {
		how = "Basınca"
	}
	for i, v := range [][2]string{{how + " yatış", seconds(stat.Down)}, {"Sakatlama", fmt.Sprintf("%%%.0f", math.Round(stat.Hurt*100))}, {"Etki alanı", area}} {
		cx := x + w*(float64(i)+0.5)/3
		c.text(v[0], cx, box.y+box.h-44, 13, text.AlignCenter, muted)
		c.text(v[1], cx, box.y+box.h-22, 20, text.AlignCenter, gold)
	}
}

// wrap yazıyı w genişliğine sığan satırlara böler.
func wrap(s string, size, w float64) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		next := strings.TrimSpace(line + " " + word)
		if line != "" && textWidth(next, size) > w {
			lines = append(lines, line)
			next = word
		}
		line = next
	}
	return append(lines, line)
}
