package game

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/sound"
	"futbol/team"
)

const (
	seatW, seatH = 23.0, 19.0
	standTop     = 76.0 // tribün skor tabelasının altında başlar
	standRows    = 3
	standBottom  = standTop + standRows*seatH
	fanSize      = 0.6
	fanKinds     = 28       // takım başına farklı taraftar sayısı
	kindDrum     = fanKinds // davulcu ve trampetçi ayrı tiptir, hep önde durur
	kindSnare    = fanKinds + 1
	lookKinds    = fanKinds + 2
	kindPet      = lookKinds // köpek ve kediler insanlardan sonra gelir
	petKinds     = 6
	seatKinds    = kindPet + petKinds
	// Bir taraftar resminin sınırları (figür birimi); ayaklar (0, 0)'dadır.
	fanLeft, fanTop, fanW, fanH = -24.0, -68.0, 72.0, 72.0
)

// crowdStamp tribün resimlerinin neye göre çizildiğidir; değişince yenilenir.
type crowdStamp struct {
	scale float64
	kits  [2]team.Kit
	gear  [2][team.ItemCount]bool
	flags [2]*ebiten.Image
}

// crowd tribündür. Yüzlerce taraftarı her karede baştan çizmek telefonu
// yorar; bu yüzden her tip bütün duruşlarıyla bir kez çizilip saklanır.
type crowd struct {
	stamp crowdStamp
	steps layer // boş basamaklar
	fans  [2][seatKinds][poseCount]*ebiten.Image
	drawn [2][seatKinds][poseCount]bool // fans'ın güncel olanları

	chant   int // süren tezahüratın kaçıncı karesi; 0 ise yok
	wait    int // sonraki tezahürata kalan kare
	slogan  int
	started int      // bugüne kadar başlayan tezahürat
	by      sim.Team // tezahüratı yapan taraf
	song    bool     // değilse yalnızca davulcular çalıyor
	goalAge int      // golden beri geçen kare
}

// person bir taraftar tipinin görünüşüdür: ten (skins), saç rengi (hairs) ve
// saç biçimi sıraları. Eşyaları ve forması takımdan gelir.
type person struct {
	skin, hair, cut       int
	woman, child, glasses bool
}

// people tribündeki insanlardır; son ikisi davulcu ve trampetçidir. Art arda
// gelenler birbirine benzemesin diye karışık sıralanmıştır.
var people = [lookKinds]person{
	{skin: 1, hair: 1, cut: 0},
	{skin: 9, hair: 0, cut: cutBraids, woman: true},
	{skin: 5, hair: 4, cut: 3, child: true},
	{skin: 3, hair: 0, cut: 4},
	{skin: 0, hair: 3, cut: cutLong, woman: true},
	{skin: 7, hair: 0, cut: cutGrandpa, glasses: true},
	{skin: 2, hair: 0, cut: cutHijab, woman: true},
	{skin: 4, hair: 0, cut: 0},
	{skin: 8, hair: 0, cut: cutAfro, woman: true, child: true},
	{skin: 6, hair: 0, cut: 1, glasses: true},
	{skin: 1, hair: 5, cut: cutBun, woman: true, glasses: true},
	{skin: 9, hair: 0, cut: 3},
	{skin: 6, hair: 0, cut: cutTail, woman: true, child: true},
	{skin: 0, hair: 5, cut: cutGrandpa},
	{skin: 4, hair: 0, cut: cutAfro, woman: true},
	{skin: 2, hair: 1, cut: 2},
	{skin: 5, hair: 4, cut: cutTail, woman: true},
	{skin: 3, hair: 0, cut: 0, child: true},
	{skin: 6, hair: 0, cut: cutLong, woman: true, glasses: true},
	{skin: 8, hair: 0, cut: 4, glasses: true},
	{skin: 1, hair: 2, cut: cutBraids, woman: true, child: true},
	{skin: 0, hair: 3, cut: 1},
	{skin: 7, hair: 1, cut: cutLong, woman: true},
	{skin: 9, hair: 5, cut: cutGrandpa, glasses: true},
	{skin: 1, hair: 0, cut: cutHijab, woman: true, glasses: true},
	{skin: 5, hair: 2, cut: 0, child: true},
	{skin: 3, hair: 0, cut: cutBun, woman: true},
	{skin: 2, hair: 0, cut: 4},
	kindDrum:  {skin: 1, hair: 1, cut: 4},
	kindSnare: {skin: 8, hair: 0, cut: cutTail, woman: true},
}

// fanLook k tipindeki taraftarın görünüşüdür: herkes her eşyayı kullanmaz.
func fanLook(k int, s *side, gear [team.ItemCount]bool) look {
	who := people[k]
	l := look{
		skin: who.skin, hair: who.hair, cut: who.cut, woman: who.woman, child: who.child, glasses: who.glasses,
		shirt: s.main(), trim: s.trim(), pattern: s.kit.Pattern, flag: s.flag,
	}
	if k == kindDrum || k == kindSnare {
		l.gear[team.Scarf] = gear[team.Scarf]
		l.gear[team.Drum], l.gear[team.Snare] = k == kindDrum, k == kindSnare
		return l
	}
	n := k % 12 // eşyalar on ikide bir aynı dağılır
	share := [team.ItemCount]bool{
		team.Scarf:     n%2 == 0 || n%3 == 0,
		team.Cap:       n%4 == 1 || n == 10,
		team.Wig:       n%6 == 3,
		team.Paint:     n%3 == 1 || n == 6,
		team.Whistle:   n == 2 || n == 5 || n == 9,
		team.Flags:     n == 0 || n == 4 || n == 11,
		team.Megaphone: n == 7,
	}
	if who.cut == cutHijab { // başörtüsünün üstüne peruk ya da şapka takılmaz
		share[team.Wig], share[team.Cap] = false, false
	}
	for i := range gear {
		l.gear[i] = gear[i] && share[i]
	}
	return l
}

// prepare takım, eşya ya da ekran değiştiyse saklanan resimleri geçersiz sayar.
func (w *crowd) prepare(g *Game, scale float64) {
	now := crowdStamp{scale: scale}
	for t := range g.sides {
		now.kits[t], now.flags[t], now.gear[t] = g.sides[t].kit, g.sides[t].flag, g.sides[t].gear
	}
	if now != w.stamp {
		w.stamp, w.drawn = now, [2][seatKinds][poseCount]bool{}
	}
}

// fan taraftarın resmidir. İlk istendiğinde çizilir: hepsini birden çizmek
// maçın ilk karesini takılmaya uğratırdı.
func (w *crowd) fan(g *Game, t sim.Team, k int, p pose) *ebiten.Image {
	img := w.fans[t][k][p]
	if w.drawn[t][k][p] {
		return img
	}
	s := w.stamp.scale * fanSize
	pw, ph := int(math.Ceil(fanW*s)), int(math.Ceil(fanH*s))
	if img != nil && img.Bounds().Dx() == pw && img.Bounds().Dy() == ph {
		img.Clear()
	} else {
		if img != nil {
			img.Deallocate()
		}
		img = ebiten.NewImage(pw, ph)
	}
	if at := (canvas{img, view{scale: s}}); k >= kindPet {
		at.seatPet(-fanLeft, -fanTop, seatPets[k-kindPet], g.sides[t].main(), g.sides[t].trim(), p)
	} else {
		l := fanLook(k, &g.sides[t], w.stamp.gear[t])
		l.pose = p
		at.figure(-fanLeft, -fanTop, 1, l)
	}
	w.fans[t][k][p], w.drawn[t][k][p] = img, true
	return img
}

// Tezahürat süreleri (kare).
const (
	chantEvery = 20 * 60
	chantSoon  = 12 * 60 // megafonlu amigo varken
)

var slogans = []string{"HAYDİ %s!", "EN BÜYÜK %s!", "%s! %s!", "ŞAMPİYON %s!", "BASTIR %s!"}

// update tezahüratı zamanlar; yalnızca maçta oyun sürerken başlar.
func (w *crowd) update(g *Game) {
	if w.goalAge++; g.match.Phase != sim.GoalScored {
		w.goalAge = 0
	}
	if w.chant > 0 {
		if w.chant++; float64(w.chant)/60 > sound.ChantLength {
			w.chant = 0
		}
		return
	}
	if g.match.Phase != sim.Playing {
		return
	}
	if w.wait--; w.wait > 0 {
		return
	}
	by, drums := sim.Home, w.started%4 == 3
	if every := 3 - g.rivalry(); w.started%every == every-1 {
		by = sim.Away
	}
	gear := g.sides[by].gear
	w.start(g, by, !drums || !gear[team.Drum] && !gear[team.Snare])
}

// rivalry iki tarafın da gerçek oyuncu olduğu maçta 1'dir: taraftarlar
// sırayla tezahürat yapar. Bilgisayara karşı rakip daha az ses çıkarır.
func (g *Game) rivalry() int {
	if g.humans == 2 {
		return 1
	}
	return 0
}

// start by taraftarlarının tezahüratını başlatır.
func (w *crowd) start(g *Game, by sim.Team, song bool) {
	gear := g.sides[by].gear
	w.chant, w.wait, w.by, w.song = 1, chantEvery, by, song
	if gear[team.Megaphone] {
		w.wait = chantSoon
	}
	w.started++
	w.slogan = w.started % len(slogans)
	g.sound.chant(gear, song)
}

// stop tezahüratı keser (maç bitince, menüye dönünce).
func (w *crowd) stop(g *Game) {
	w.chant, w.wait = 0, 5*60
	g.sound.stopChant()
}

// beat tezahürattaki vuruşa yakınlıktır, 0..1.
func (w *crowd) beat() float64 {
	if w.chant == 0 {
		return 0
	}
	return sound.Beat(float64(w.chant) / 60)
}

// hash koltuğa özgü, hep aynı kalan bir sayıdır.
func hash(a, b int) uint32 {
	h := uint32(a)*2654435761 ^ uint32(b)*1597334677
	h ^= h >> 15
	h *= 2246822519
	return h ^ h>>13
}

// draw tribünü çizer: yalnızca sahanın üstündedir ki oyun kalabalığın içinde
// kaybolmasın. Solda ev sahibi, sağda deplasman taraftarı oturur. Sahadan önce
// çağrılır.
func (w *crowd) draw(g *Game, c canvas) {
	w.prepare(g, c.scale)
	area := g.view.visible()
	w.steps.draw(c, func(c canvas) {
		concrete, step := color.NRGBA{52, 60, 66, 255}, color.NRGBA{68, 78, 84, 255}
		c.rect(area.x, standTop, area.w, standBottom-standTop, concrete)
		for r := 1; r < standRows; r++ {
			c.rect(area.x, standTop+float64(r)*seatH, area.w, 2, step)
		}
	})

	cols := int(area.w/seatW/2) + 1
	crazy := g.screen == matchScreen && g.match.Rules.Crazy
	type bubble struct {
		e       emoji
		x, y, r float64
	}
	var bubbles []bubble
	for r := range standRows {
		feet := standTop + float64(r+1)*seatH - 2
		for n := -cols; n <= cols; n++ {
			h := hash(n+1000, r)
			x := designW/2 + (float64(n)+float64(r%2)/2)*seatW + float64(h%5) - 2
			t := sim.Home
			if x > designW/2 {
				t = sim.Away
			}
			if math.Abs(x-designW/2) < tunnelHalf+8 {
				continue // tünelin yeri
			}
			if k, ok := petSeat(n, r); ok && !w.inBand(g, t, x, feet) {
				lift, p := w.petAct(g, t, int(h))
				if r < standRows-1 { // öndekilerin arkasında kaybolmasın: koltuğun üstüne çıkar
					lift += 8
				}
				w.put(g, c, t, k, p, x, feet-lift)
				continue
			}
			if float64(h>>8%1000)/1000 > g.sides[t].fill || w.inBand(g, t, x, feet) {
				continue
			}
			k := int(h >> 16 % fanKinds)
			dx, lift, p := w.act(g, t, int(h), fanLook(k, &g.sides[t], g.sides[t].gear).gear[team.Flags])
			w.put(g, c, t, k, p, x+dx, feet-lift)
			if crazy {
				if e, size := w.feel(g, g.match.Mood[t], int(h)); size > 0 {
					bubbles = append(bubbles, bubble{e, x + dx, feet - lift - 33, 8.5 * size})
				}
			}
		}
	}
	for t := range g.sides {
		for i, b := range band {
			if k := b.kind; g.sides[t].gear[[]team.Item{team.Drum, team.Snare}[k-fanKinds]] {
				x := b.x
				if t == 1 {
					x = designW - x
				}
				lift, p := w.drumming(g, sim.Team(t), i, k)
				w.put(g, c, sim.Team(t), k, p, x, b.feet-lift)
			}
		}
	}
	for _, b := range bubbles {
		c.emoji(b.e, b.x, b.y, b.r)
	}
}

// put saklanan taraftar resmini ayakları (x, feet) noktasına gelecek biçimde basar.
func (w *crowd) put(g *Game, c canvas, t sim.Team, k int, p pose, x, feet float64) {
	px, py := c.xy(x+fanLeft*fanSize, feet+fanTop*fanSize)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(float64(px)), math.Round(float64(py)))
	c.img.DrawImage(w.fan(g, t, k, p), op)
}

// band davulcuların yerleridir: ortaya yakın, en önde; deplasman tarafı aynadaki gibidir.
var band = []struct {
	x, feet float64
	kind    int
}{
	{478, standBottom - 2, kindSnare}, {510, standBottom - 2, kindDrum}, {542, standBottom - 2, kindSnare},
	{574, standBottom - 2, kindDrum}, {606, standBottom - 2, kindSnare},
}

// inBand koltuğun davulculara ayrılan yerde olduğunu söyler.
func (w *crowd) inBand(g *Game, t sim.Team, x, feet float64) bool {
	if gear := g.sides[t].gear; !gear[team.Drum] && !gear[team.Snare] {
		return false
	}
	if t == sim.Away {
		x = designW - x
	}
	return x > 458 && x < 626 && feet > standBottom-seatH
}

// drumming davulcunun hareketidir: eller çalınan sesle aynı anda iner.
func (w *crowd) drumming(g *Game, t sim.Team, i, kind int) (lift float64, p pose) {
	if w.chant == 0 || w.by != t {
		now := float64(g.ticks)/60 + float64(i)*1.7
		if math.Sin(now*0.9) > 0.8 && int(now*5)%2 == 0 { // ara sıra boşta tıklatır
			return 0, poseHitR
		}
		return 0.8 * math.Abs(math.Sin(now*1.3)), poseHitL
	}
	strike := sound.DrumStrike
	if kind == kindSnare {
		strike = sound.SnareStrike
	}
	n, near := strike(float64(w.chant)/60 - float64(i)*0.012)
	if p = poseHitL; n%2 == 1 {
		p = poseHitR
	}
	return 2.2 * near, p
}

// act bir taraftarın o anda ne yaptığıdır. seat koltuğun numarasıdır; huyu,
// gecikmesi ve tarzı ondan türer, böylece kimse kimseyle birebir aynı anda
// hareket etmez.
func (w *crowd) act(g *Game, t sim.Team, seat int, flag bool) (dx, lift float64, p pose) {
	trait := func(n int) float64 { return float64(hash(seat, n)%1000) / 1000 }
	now := float64(g.ticks)/60 + 40*trait(0)
	hop := func(speed float64) float64 { return math.Abs(math.Sin(now * speed)) }

	if g.match.Phase == sim.GoalScored {
		age := float64(w.goalAge)/60 - 0.45*trait(1) // herkes golü aynı anda fark etmez
		switch style := trait(2); {
		case age < 0:
		case g.match.LastScorer != t:
			if style < 0.4 {
				return 0, 0, poseHead
			}
			return 0, 0, poseIdle
		case flag || style < 0.55:
			return 0, (3 + 7*trait(3)) * hop(7+5*trait(4)), poseUp
		case style < 0.75:
			return 0, (2 + 5*trait(3)) * hop(8+4*trait(4)), poseFist
		case style < 0.9:
			return 2.5 * math.Sin(now*6), 2 * hop(6), poseScarf
		default:
			return 0, hop(5), []pose{poseOpen, poseClap}[int(now*9)%2]
		}
	}

	if at := float64(w.chant) / 60; w.chant > 0 && w.by == t && trait(5) > 0.14 {
		join, leave := 1.5*trait(6)*trait(6), sound.ChantLength-0.9*trait(7)
		at -= 0.2 * trait(8) // ses arkadaki koltuğa geç varır
		resting := float64(hash(seat, 100+int(at/2))%1000) < 130
		if at > join && at < leave && !resting {
			beat := sound.Beat(at)
			sway := math.Sin(math.Pi*at + trait(9))
			style := trait(10)
			switch {
			case flag:
				if p = poseUp; sway < -0.3 {
					p = poseFist
				}
				return 2 * sway, 1.5 * beat, p
			case style < 0.38 || !w.song && style < 0.7:
				if p = poseOpen; beat > 0.3 {
					p = poseClap
				}
				return 0, 1.3 * beat, p
			case style < 0.6:
				return 0, (2.5 + 5*trait(3)) * beat, poseUp
			case style < 0.74:
				if beat > 0.3 {
					p = poseFist
				}
				return 0, 2 * beat, p
			case style < 0.88:
				return 3 * sway, 0, poseScarf
			default:
				return 1.6 * sway, 0, poseIdle
			}
		}
	}

	if g.match.Rules.Crazy { // trol modunda keyif bütün bedene yansır
		switch angry := trait(12); {
		case g.match.Mood[t] < -0.3 && angry < 0.45:
			return 2 * math.Sin(now*(9+5*trait(4))), hop(6), poseFist
		case g.match.Mood[t] < -0.3 && angry < 0.6:
			return 0, 0, poseHead
		case g.match.Mood[t] > 0.35 && angry < 0.45:
			return 0, (2 + 4*trait(3)) * hop(6+3*trait(4)), poseUp
		}
	}

	// Tezahürat yokken: herkes birkaç saniyede bir başka bir şey yapar.
	span := 2.5 + 3.5*trait(11)
	mood := float64(hash(seat, 1000+int(now/span))%1000) / 1000
	excited := 0.0
	if g.match.Phase == sim.Playing {
		near := 1 - math.Abs(g.match.Ball.Pos.X-t.TargetGoal().X)/(sim.FieldW/2)
		excited = 0.3 * max(0, near)
	} else if g.match.Phase == sim.Entrance { // takımını alkışlarla karşılar
		excited = 0.4
	}
	switch {
	case mood < 0.04+excited/2:
		return 0, 2 * hop(6), poseFist
	case mood < 0.08+excited:
		return 0, 2.5 * hop(5+2*trait(4)), poseUp
	case mood < 0.17+excited:
		return 0, 0, []pose{poseOpen, poseClap}[int(now*(5+3*trait(4)))%2]
	case flag && mood < 0.6:
		if math.Sin(now*(1.5+trait(4))) > 0 {
			p = poseUp
		}
		return 0, 0, p
	case mood < 0.4:
		return 1.3 * math.Sin(now*(0.8+trait(4))), 0, poseIdle
	}
	return 0, 0.7 * hop(0.6+0.6*trait(4)), poseIdle
}

// drawBanner tezahüratın sözünü tribünün önüne asar.
func (w *crowd) drawBanner(g *Game, c canvas) {
	if w.chant == 0 || !w.song {
		return
	}
	side := &g.sides[w.by]
	s := sloganText(w.slogan, side.name)
	const size = 22
	wide := textWidth(s, size) + 36
	x, y := 250.0, 118-3*w.beat()
	if w.by == sim.Away {
		x = designW - x
	}
	clr, back := side.tagColors()
	c.rect(x-wide/2-3, y-18, wide+6, 36, ink)
	c.rect(x-wide/2, y-15, wide, 30, back)
	c.text(s, x, y, size, text.AlignCenter, clr)
}

// readable zeminin üstünde okunan siyah ya da beyazı seçer.
func readable(back color.NRGBA) color.NRGBA {
	if int(back.R)*3+int(back.G)*6+int(back.B) > 1500 {
		return ink
	}
	return white
}

func sloganText(i int, name string) string { return strings.ReplaceAll(slogans[i], "%s", name) }
