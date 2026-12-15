package game

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/team"
)

// Trol modunun görünen yüzü. Ne olduğuna sim karar verir; burası yalnızca çizer,
// bu yüzden online maçta iki ekranda da aynı şey olur.

// pop sahada beliren çizgi film yazısıdır.
type pop struct {
	text string
	x, y float64 // saha koordinatı
	age  int
	clr  color.NRGBA
}

const popLife = 55 // kare

// craziness trol modunun ekrandaki durumudur.
type craziness struct {
	down, hurt [2 * sim.MaxTeam]float64 // önceki karedeki değerler
	pops       []pop
	ready      bool // who dolduruldu
	who        [2 * sim.MaxTeam]int
	dog        bool                    // top önceki karede köpekteydi
	alarm      int                     // büyük uyarı yazısının kalan karesi
	alert      string                  // o yazı
	by         sim.Team                // yazının anlattığı misafirin takımı
	guest      sim.RunnerKind          // önceki karede sahada olan misafir
	looks      [sim.MaxRunners]sim.Vec // misafirlerin baktığı yön; yumuşak döner
}

// showTricks hile düğmesini yalnızca işe yaradığı maçta ve düğmelerin
// yerleştirildiği ekranlarda gösterir.
func (g *Game) showTricks() {
	g.touch.tricks = g.screen != matchScreen || g.tricksOn()
}

// tricksOn bu maçta tekme ve çalım atılabildiğini söyler.
func (g *Game) tricksOn() bool { return g.match.Rules.Crazy && g.match.Rules.Allows(sim.Tricks) }

var (
	knockWords = []string{"KÜT!", "PAT!", "BAYILDI!", "OF OF!", "YANDIM!", "ANNEM!"}
	trickWords = []string{"ÇALIM!", "OLEEY!", "BELİ KIRILDI!"}
	colorPop   = color.NRGBA{255, 240, 120, 255}
)

// updateCrazy son adımda olanlardan yazıları çıkarır.
func (g *Game) updateCrazy() {
	z, m := &g.crazy, g.match
	z.alarm = max(0, z.alarm-1)
	live := z.pops[:0]
	for _, p := range z.pops {
		if p.age++; p.age < popLife {
			live = append(live, p)
		}
	}
	z.pops = live
	say := func(list []string, at sim.Vec, clr color.NRGBA) {
		z.pops = append(z.pops, pop{list[rand.IntN(len(list))], at.X, at.Y, 0, clr})
	}
	for i := range m.Players { // yedekler normal maçta da girer
		p := &m.Players[i]
		if len(z.pops) < 12 && p.Who != z.who[i] && z.ready {
			name := g.card(p).Name
			if name == "" {
				name = itoa(p.Who+1) + " NUMARA"
			}
			say([]string{name + " OYUNDA"}, p.Pos, white)
		}
		z.who[i] = p.Who
	}
	z.ready = true
	if !m.Rules.Crazy {
		return
	}
	for i := range m.Players {
		p := &m.Players[i]
		if p.Down > z.down[i]+0.05 {
			switch {
			case p.Hurt > z.hurt[i]+0.05:
				say([]string{"SAKATLANDI!"}, p.Pos, colorBad)
			case !m.Ref.Sees(p.Pos) && g.kicked(p) && rand.IntN(2) == 0:
				say([]string{"HAKEM GÖRMEDİ!"}, p.Pos, white)
			default:
				say(knockWords, p.Pos, colorPop)
			}
		}
		z.down[i], z.hurt[i] = p.Down, p.Hurt
	}
	if has := m.DogHasBall(); has != z.dog {
		if z.dog = has; has {
			g.announce(m.Runners[sim.DogSlot].Team, "KÖPEĞİ TOPU KAPTI!")
		}
	}
	for i := range m.Runners {
		switch r := &m.Runners[i]; {
		case r.Kind == sim.NoRunner:
			z.looks[i] = sim.Vec{}
		case z.looks[i] == sim.Vec{}:
			z.looks[i] = heading(r)
		case r.Vel.Len() > 25: // dururken olduğu yere bakar
			z.looks[i] = sim.Turn(z.looks[i], r.Vel, guestTurn*sim.DT)
		}
	}
	guest := sim.NoRunner
	for i := range m.Runners {
		r := &m.Runners[i]
		what, ok := guestWords[r.Kind]
		if !ok {
			continue
		}
		if guest = r.Kind; z.guest != guest {
			g.announce(r.Team, what)
		}
	}
	z.guest = guest
	for _, e := range m.Events {
		switch e.Kind {
		case sim.EvMeow:
			say([]string{"MİYAV!", "AY ÇOK TATLI!", "PISI PISI!"}, m.Runners[sim.CatSlot].Pos, pink)
		case sim.EvTrick:
			if g.carrier < len(m.Players) {
				say(trickWords, m.Players[g.carrier].Pos, marker[1])
			}
		}
	}
}

// guestWords sahaya giren misafirin takım adından sonra gelen duyurusudur.
var guestWords = map[sim.RunnerKind]string{
	sim.Invader: "TARAFTARI SAHADA!", sim.StrayDog: "KÖPEĞİ SAHADA!", sim.StrayCat: "KEDİSİ SAHADA!",
}

// guestTurn misafirlerin saniyede en çok kaç radyan döndüğüdür.
const guestTurn = 11.0

// heading koştuğu yöndür; duruyorsa sahaya bakar.
func heading(r *sim.Runner) sim.Vec {
	if f := r.Vel.Norm(); f != (sim.Vec{}) {
		return f
	}
	return sim.Vec{Y: 1}
}

// announce t takımının misafirini büyük yazıyla duyurur.
func (g *Game) announce(t sim.Team, what string) {
	g.crazy.alarm, g.crazy.by, g.crazy.alert = 130, t, g.sides[t].name+" "+what
}

// kicked p'nin yanında, tekmeyi atmış olabilecek bir rakip olduğunu söyler.
func (g *Game) kicked(p *sim.Player) bool {
	for i := range g.match.Players {
		if o := &g.match.Players[i]; o.Team != p.Team && o.Lunge > 0 && o.Pos.Dist(p.Pos) < 60 {
			return true
		}
	}
	return false
}

// drawLitter yerdeki eşyaları ve uçanların düşeceği yeri çizer; futbolcuların
// altında kalır.
func (g *Game) drawLitter(c canvas) {
	for i := range g.match.Items {
		it := &g.match.Items[i]
		if it.Kind == sim.NoItem {
			continue
		}
		ground, height := it.At()
		x, y := fieldX+ground.X, fieldY+ground.Y
		if !it.Landed() {
			// Küçülen halka: düşeceği yeri gören kaçabilir.
			left := 1 - it.Age/it.Flight
			tx, ty := fieldX+it.To.X, fieldY+it.To.Y
			clr := colorBad
			clr.A = uint8(230 - 150*left)
			c.circle(tx, ty, 3, clr)
			// ring her yarıçapı saklar; basamaklı ki birkaç resim yetsin.
			c.ring(tx, ty, 12+4*math.Ceil(left*5)+math.Round(22*(sim.ItemStats[it.Kind].Reach-1)), 2.5, clr)
			if ground.Y > 0 {
				c.circle(x, y, 6-height/40, shadow)
			}
			continue
		}
		stat, wet, mid := sim.ItemStats[it.Kind], itemLooks[it.Kind].wet, itemLooks[it.Kind].mid
		switch spin := float64(hash(i, int(it.To.X))%628) / 100; {
		case stat.Splat:
			c.circle(x, y, 10, wet)
			for k := range 7 {
				s, o := math.Sincos(spin + float64(k)*0.9)
				d := 11 + float64(hash(k, int(it.To.Y))%8)
				c.circle(x+o*d, y+s*d, 2+float64(k%3), wet)
			}
			c.circle(x, y, 4.5, mid)
		case it.Kind == sim.Banana: // kabuk: üç dilim
			for k := range 3 {
				s, o := math.Sincos(spin + float64(k)*2.09)
				c.capsule(x, y, x+o*10, y+s*10, 5, peel)
				c.circle(x+o*11, y+s*11, 1.8, peelTip)
			}
		default:
			if stat.Slick { // parlak leke: buraya basma
				c.circle(x, y, 15*stat.Reach, slickSpot)
			}
			c.item(it.Kind, x, y, spin, 1)
		}
	}
}

// slickSpot kaygan eşyanın altındaki lekedir.
var slickSpot = color.NRGBA{226, 242, 255, 90}

// Görevlinin giysisi: sarı yelek.
var guardKit = team.Kit{Main: 5, Trim: 16, Pattern: team.Hoops}

// drawRunners sahaya dalan taraftarları ve görevliyi çizer.
func (g *Game) drawRunners(c canvas) {
	for i := range g.match.Runners {
		r, f := &g.match.Runners[i], g.crazy.looks[i]
		if f == (sim.Vec{}) {
			f = heading(r)
		}
		switch r.Kind {
		case sim.NoRunner:
		case sim.StrayDog, sim.StrayCat:
			g.drawRing(c, r)
			drawPet(c, r, f, g.ticks)
			g.drawCollar(c, r, f)
			g.drawTag(c, r)
		case sim.Invader:
			g.drawRing(c, r)
			g.drawRunner(c, i, r, f)
			g.drawTag(c, r)
		default:
			g.drawRunner(c, i, r, f)
		}
	}
}

// tagColors takımın etiketinde okunan yazı ve zemin renkleridir.
func (s *side) tagColors() (clr, back color.NRGBA) {
	light := func(c color.NRGBA) int { return (3*int(c.R) + 6*int(c.G) + int(c.B)) / 10 }
	clr, back = s.trim(), s.main()
	// Kırmızıyla mavi uzak renklerdir ama üst üste okunmaz: parlaklığa bakılır.
	if d := light(clr) - light(back); max(d, -d) < 90 {
		clr = readable(back)
	}
	return clr, back
}

// drawRing misafirin altına takımının renginde bir leke koyar.
func (g *Game) drawRing(c canvas, r *sim.Runner) {
	clr, back := g.sides[r.Team].tagColors()
	x, y := fieldX+r.Pos.X, fieldY+r.Pos.Y
	size := 25.0
	if r.Kind == sim.Invader { // gerdiği atkı da içine sığsın
		size = 30
	}
	c.ring(x, y, size, 5, back)
	c.ring(x, y, size+3, 1.5, clr)
}

// drawCollar hayvanın boynuna takımının fularını takar.
func (g *Game) drawCollar(c canvas, r *sim.Runner, f sim.Vec) {
	x, y := fieldX+r.Pos.X+f.X*7, fieldY+r.Pos.Y+f.Y*7
	c.capsule(x-f.Y*6, y+f.X*6, x+f.Y*6, y-f.X*6, 5, g.sides[r.Team].main())
}

// drawTag misafirin altına hangi takımdan geldiğini yazar.
func (g *Game) drawTag(c canvas, r *sim.Runner) {
	s := &g.sides[r.Team]
	if s.name == "" {
		return
	}
	const size, room = 13, 130
	clr, back := s.tagColors()
	w := min(room, textWidth(s.name, size)) + 14
	x, y := fieldX+r.Pos.X, fieldY+r.Pos.Y+43
	c.rect(x-w/2-1.5, y-10.5, w+3, 21, clr)
	c.rect(x-w/2, y-9, w, 18, back)
	c.fit(s.name, x, y+1, size, room, text.AlignCenter, clr)
}

// drawRunner tek bir taraftarı ya da görevliyi çizer; i görünüşünü seçer.
func (g *Game) drawRunner(c canvas, i int, r *sim.Runner, f sim.Vec) {
	x, y := fieldX+r.Pos.X, fieldY+r.Pos.Y
	c.circle(x+4, y+6, sim.PlayerR, shadow)
	if r.Kind == sim.Guard {
		p := sim.Player{Pos: r.Pos, Vel: r.Vel, Facing: f, Slot: 1 + i}
		drawPlayer(c, &p, &side{kit: guardKit}, team.Card{Name: "?", Skin: (i*2 + 1) % team.Skins, Hair: i}, g.ticks)
		c.emoji(emojiAngry, x, y-30, 11)
		return
	}
	face := emojiLaugh
	if r.Caught {
		face = emojiCry
	}
	drawFan(pen{c, x, y, 1, f.Y, f.X}, r, &g.sides[r.Team], skins[1], hairs[2], g.ticks)
	c.emoji(face, x, y-34, 11)
}

// drawFan üstü çıplak koşan taraftardır; kalem +x yönüne bakar. Takım atkısını
// iki eliyle başının önünde gerer, yakalanınca kolları iner, atkı boynuna düşer.
func drawFan(p pen, r *sim.Runner, s *side, skin, hair color.NRGBA, ticks int) {
	now := float64(ticks)
	run := math.Sin(now*0.42) * min(1, r.Vel.Len()/150)
	edge, main, trim := darker(skin), s.main(), s.trim()
	for _, k := range []float64{-1, 1} { // bacaklar: biri öndeyken öteki arkada
		to := 1 + 13*run*k
		p.bar(-3, 4.5*k, to, 5*k, 6, edge)
		p.bar(-3, 4.5*k, to, 5*k, 4.4, skin)
		p.ball(to+1, 5*k, 2.6, white)
	}
	twist := 2.2 * run // omuzlar bacakların tersine döner
	p.rod(-4, -5.5, -4, 5.5, 9, main)
	p.rod(twist, -7.5, -twist, 7.5, 11.5, skin)

	arm := func(k, hx, hy float64) {
		sx := -twist * k
		p.bar(sx, 9*k, hx, hy*k, 6, edge)
		p.bar(sx, 9*k, hx, hy*k, 4.4, skin)
		p.ball(hx, hy*k, 2.8, skin)
	}
	head := func() {
		p.ball(1, 0, 6.6, hair)
		p.dot(3.8, 0, 5.2, skin)
	}
	if r.Caught {
		for _, k := range []float64{-1, 1} {
			arm(k, -8, 10)
			p.rod(3, 5*k, 10, 4*k, 4, main) // boynundan sarkan uçlar
			p.bar(8, 4.3*k, 9, 4.2*k, 4, trim)
		}
		p.rod(-1, -5.5, -1, 5.5, 5, main)
		head()
		return
	}
	head()
	const reach, half, parts = 14.0, 14.0, 6
	for _, k := range []float64{-1, 1} {
		arm(k, reach, half)
	}
	// Atkı: eller arasında dalgalanan çizgili bant, uçları ellerden biraz taşar.
	at := func(n int) (float64, float64) {
		v := -1 + 2*float64(n)/parts
		return reach + 1 + (1-v*v)*(2.5+1.8*math.Sin(now*0.3+3*v)), v * (half + 5)
	}
	for _, w := range []float64{8, 6} { // önce koyu kenar, sonra renkler
		for n := range parts {
			x0, y0 := at(n)
			x1, y1 := at(n + 1)
			clr := []color.NRGBA{main, trim}[n%2]
			if w == 8 {
				clr = ink
			}
			p.bar(x0, y0, x1, y1, w, clr)
		}
	}
}

// drawFlying havadaki eşyaları ve yazıları her şeyin üstüne çizer.
func (g *Game) drawFlying(c canvas) {
	for i := range g.match.Items {
		it := &g.match.Items[i]
		if it.Kind == sim.NoItem || it.Landed() {
			continue
		}
		ground, height := it.At()
		c.item(it.Kind, fieldX+ground.X, fieldY+ground.Y-height, it.Age*9, 1.1+height/170)
	}
	for _, p := range g.crazy.pops {
		grow := min(1, float64(p.age)/6)
		size, y := 24*grow, fieldY+p.y-34-float64(p.age)*0.5
		if size < 1 {
			continue
		}
		clr, back := p.clr, ink
		if left := popLife - p.age; left < 15 {
			clr.A, back.A = uint8(17*left), uint8(17*left)
		}
		c.text(p.text, fieldX+p.x+2, y+2, size, text.AlignCenter, back)
		c.text(p.text, fieldX+p.x, y, size, text.AlignCenter, clr)
	}
	if g.crazy.alarm > 0 && g.match.Ref.Show <= 0 && g.crazy.alarm/8%4 != 0 {
		const size, room = 30, 760
		y := fieldY + sim.FieldH - 45 // altta: misafirler üstten girer, önlerini kapatmasın
		clr, back := g.sides[g.crazy.by].tagColors()
		w := min(room, textWidth(g.crazy.alert, size)) + 40
		c.rect(designW/2-w/2-3, y-23, w+6, 46, clr)
		c.rect(designW/2-w/2, y-20, w, 40, back)
		c.fit(g.crazy.alert, designW/2, y+1, size, room, text.AlignCenter, clr)
	}
}

// drawDown yerde sırtüstü yatan futbolcudur.
func drawDown(c canvas, p *sim.Player, body, trim, skin, hair color.NRGBA, ticks int) {
	f := p.Facing
	s := sim.Vec{X: -f.Y, Y: f.X}
	at := func(along, across float64) (float64, float64) {
		return fieldX + p.Pos.X + f.X*along + s.X*across, fieldY + p.Pos.Y + f.Y*along + s.Y*across
	}
	bar := func(a0, b0, a1, b1, w float64, clr color.Color) {
		x0, y0 := at(a0, b0)
		x1, y1 := at(a1, b1)
		c.capsule(x0, y0, x1, y1, w, clr)
	}
	twitch := 1.5 * math.Sin(float64(ticks)*0.3)
	for _, k := range []float64{-1, 1} {
		bar(-9, 4*k, -21, 8*k+twitch, 6, ink)
		bar(6, 6*k, 9, 18*k, 5, skin)
	}
	bar(-7, 0, 6, 0, 17, darker(body))
	bar(-7, 0, 6, 0, 14, body)
	bar(-7, 0, 6, 0, 3, trim)
	x, y := at(19, 0)
	c.circle(x, y, 7.5, hair)
	x, y = at(16.5, 0)
	c.circle(x, y, 7, skin)
	for _, k := range []float64{-2.8, 2.8} { // gözleri çarpı
		bar(15.5, k-1.4, 18.5, k+1.4, 1.2, ink)
		bar(18.5, k-1.4, 15.5, k+1.4, 1.2, ink)
	}
	for i := range 4 {
		sin, cos := math.Sincos(float64(ticks)*0.12 + float64(i)*math.Pi/2)
		c.circle(x+cos*14, y-8+sin*5, 2.4, gold)
	}
}

// drawPlaster sakat oyuncunun üstündeki ilk yardım işaretidir.
func drawPlaster(c canvas, x, y float64) {
	c.circle(x, y, 7, ink)
	c.circle(x, y, 6, white)
	c.capsule(x-3, y, x+3, y, 2.2, tomatoRed)
	c.capsule(x, y-3, x, y+3, 2.2, tomatoRed)
}
