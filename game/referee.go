package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"futbol/sim"
	"futbol/team"
)

var (
	refKit     = team.Kit{Main: 16, Trim: 5, Pattern: team.Sash}
	cardColors = [...]color.NRGBA{sim.YellowCard: {255, 214, 40, 255}, sim.RedCard: {226, 40, 44, 255}}
)

// cone tepesi x,y'de olan, a yönüne bakan dilimdir; half açısının yarısıdır.
func (c canvas) cone(x, y, r, a, half float64, clr color.Color) {
	var p vector.Path
	px, py := c.xy(x, y)
	p.MoveTo(px, py)
	p.Arc(px, py, float32(r*c.scale), float32(a-half), float32(a+half), vector.Clockwise)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(c.img, &p, nil, op)
}

// watched hakemin bu ekrandaki insanlardan birinin oyuncusunu gördüğünü söyler.
func (g *Game) watched() bool {
	m := g.match
	if m.Phase == sim.Entrance {
		return false
	}
	for t, i := range m.Controlled {
		if i >= 0 && g.yours(sim.Team(t)) && m.Ref.Sees(m.Players[i].Pos) {
			return true
		}
	}
	return false
}

// drawSight hakemin gördüğü alanı çizer. Yalnızca trol modunda anlamlıdır:
// içindeyken hile yapan kart görür.
func (g *Game) drawSight(c canvas) {
	r := &g.match.Ref
	if !g.tricksOn() || g.screen != matchScreen || r.Busy > 0 || r.Down > 0 || g.match.Phase == sim.Entrance {
		return
	}
	clr := color.NRGBA{255, 255, 255, 22}
	if g.watched() {
		clr = color.NRGBA{255, 209, 72, 44}
	}
	c.cone(fieldX+r.Pos.X, fieldY+r.Pos.Y, sim.SightFar, math.Atan2(r.Look.Y, r.Look.X), sim.SightHalf, clr)
}

func (g *Game) drawReferee(c canvas) {
	r := &g.match.Ref
	p := sim.Player{Pos: r.Pos, Vel: r.Vel, Facing: r.Look, Slot: 1, Down: r.Down}
	s := side{kit: refKit}
	x, y := fieldX+r.Pos.X, fieldY+r.Pos.Y
	c.circle(x+4, y+6, sim.PlayerR, shadow)
	drawPlayer(c, &p, &s, team.Card{Name: "Hakem", Skin: 1, Hair: 1}, g.ticks)
	switch {
	case r.Down > 0:
	case r.Show > 0:
		clr := cardColors[r.Card]
		c.capsule(x+6, y-8, x+9, y-20, 5, ink)
		c.rect(x+2, y-43, 17, 24, ink)
		c.rect(x+4, y-41, 13, 20, clr)
	case r.Busy > 0: // telefonuna dalmış
		c.item(sim.Phone, x+r.Look.X*13, y+r.Look.Y*13, 0.3, 0.8)
		c.text("...", x, y-30+2*math.Sin(float64(g.ticks)*0.15), 22, text.AlignCenter, white)
	case g.tricksOn() && g.watched():
		c.circle(x, y-28, 11, ink)
		c.icon(iconEye, x, y-28, 17, gold)
	}
}

// drawBooking kart gösterilirken ekranın ortasındaki yazıdır.
func (g *Game) drawBooking(c canvas) {
	r := &g.match.Ref
	if r.Show <= 0 {
		return
	}
	p := &g.match.Players[r.On]
	title := "SARI KART"
	if r.Card == sim.RedCard {
		title = "KIRMIZI KART"
		if p.Yellow > 1 {
			title = "İKİNCİ SARIDAN KIRMIZI"
		}
	}
	name := g.card(p).Name
	if name == "" {
		name = itoa(p.Who+1) + " numara"
	}
	const y = 144
	c.rect(designW/2-270, y, 540, 96, panelBack)
	c.rect(designW/2-270, y, 8, 96, cardColors[r.Card])
	c.rect(designW/2-236, y+18, 42, 60, cardColors[r.Card])
	c.fit(title, designW/2-172, y+32, 32, 424, text.AlignStart, cardColors[r.Card])
	c.fit(name+", "+g.sides[p.Team].name, designW/2-172, y+69, 20, 424, text.AlignStart, white)
}

// benchButton takımın sahanın altındaki kulübesidir. Dokunmatikte parmağın
// basacağı kulübe büyür.
func (g *Game) benchButton(t sim.Team) button {
	b := button{x: 176, y: 671, w: 148, h: 27}
	if g.touch.active && g.yours(t) {
		b = button{x: 130, y: 671, w: 194, h: 45}
	}
	if t == sim.Away {
		b.x = designW - b.x - b.w
	}
	return b
}

// yours takımı bu ekrandaki bir insanın yönettiğini söyler.
func (g *Game) yours(t sim.Team) bool { return g.humans == 2 || t == g.you() }

// benches bu ekranda basılarak oyuncu değiştirilebilen kulübelerdir: kulübenin
// girdisi aynı sıradaki oyuncunundur.
func (g *Game) benches() []button {
	if g.screen != matchScreen || g.paused || g.match.Phase == sim.FullTime {
		return nil
	}
	if g.humans == 2 {
		return []button{g.benchButton(sim.Home), g.benchButton(sim.Away)}
	}
	return []button{g.benchButton(g.you())}
}

func (g *Game) drawBenches(c canvas) {
	over := g.mouse.over(g.benches())
	for t := range g.sides {
		b, mine := g.benchButton(sim.Team(t)), g.yours(sim.Team(t))
		k := b.w / 148
		c.rect(b.x, b.y, b.w, b.h, panelBack)
		if mine {
			edge := touchEdge
			if over >= 0 && (g.humans == 1 || over == t) && !g.touch.active {
				edge = gold
			}
			c.frame(b.x, b.y, b.w, b.h, 1.5, edge)
		}
		key := "R"
		if g.humans == 2 && t == 1 {
			key = "End"
		}
		if mine && !g.touch.active {
			c.text(key, b.x+22*k, b.y+b.h/2, 14, text.AlignCenter, gold)
		} else {
			c.icon(iconSwap, b.x+22*k, b.y+b.h/2, 17*k, muted)
		}
		for i, r := range g.match.Bench[t] {
			x, y := b.x+(60+float64(i)*33)*k, b.y+b.h/2
			card := g.sides[t].cards[r.Who]
			if card.Name == "" {
				card = stranger(r.Who)
			}
			body := g.sides[t].main()
			if r.Used { // oynadı ya da atıldı
				body = darker(body)
			}
			c.capsule(x-6*k, y+3*k, x+6*k, y+3*k, 11*k, darker(body))
			c.capsule(x-6*k, y+3*k, x+6*k, y+3*k, 9*k, body)
			c.circle(x, y-2*k, 6*k, hairs[card.Hair])
			c.circle(x, y, 5*k, skins[card.Skin])
			if r.Used {
				c.line(x-8*k, y-8*k, x+8*k, y+8*k, 2.5*k, colorBad)
			}
		}
	}
}

var (
	furBrown  = color.NRGBA{176, 112, 58, 255}
	furDark   = color.NRGBA{112, 66, 34, 255}
	furOrange = color.NRGBA{240, 150, 60, 255}
)

// drawPet köpeği ya da kediyi yukarıdan görünüşüyle çizer.
func drawPet(c canvas, r *sim.Runner, f sim.Vec, ticks int) {
	k, fur, dark := 1.15, furBrown, furDark
	if r.Kind == sim.StrayCat {
		k, fur, dark = 0.85, furOrange, furBrown
	}
	p := pen{c, fieldX + r.Pos.X, fieldY + r.Pos.Y, k, f.Y, f.X} // +x ileri bakar
	run := math.Sin(float64(ticks)*0.6) * min(1, r.Vel.Len()/120)
	c.circle(p.x+3, p.y+5, 11*k, shadow)
	for _, side := range []float64{-1, 1} {
		p.bar(6, 5*side, 8+4*run*side, 7*side, 4, dark)
		p.bar(-8, 5*side, -9-4*run*side, 7*side, 4, dark)
	}
	if r.Kind == sim.StrayCat {
		sway := 5 * math.Sin(float64(ticks)*0.12)
		p.bar(-11, 0, -18, sway*0.5, 3.4, fur)
		p.bar(-18, sway*0.5, -24, sway, 3.4, dark)
	} else {
		p.bar(-11, 0, -19, 6*math.Sin(float64(ticks)*0.7), 4, dark)
	}
	p.rod(-8, 0, 5, 0, 12, fur)
	if r.Kind == sim.StrayCat {
		for _, x := range []float64{-8, -3, 2} {
			p.bar(x, -4, x, 4, 1.8, dark)
		}
	} else {
		p.dot(-5, 2, 4, dark)
	}
	p.ball(13, 0, 6.5, fur)
	for _, side := range []float64{-1, 1} {
		if r.Kind == sim.StrayCat {
			p.bar(11, 5*side, 8.5, 7.5*side, 3, dark)
		} else { // sarkık kulaklar
			p.bar(12, 6*side, 8, 8.5*side, 4.4, dark)
		}
		p.dot(15.5, 2.6*side, 1.3, ink)
	}
	if r.Kind == sim.StrayDog {
		p.bar(17, 0, 20, 0, 5.4, eggShell)
		p.dot(22, 0, 2, ink)
	} else {
		p.dot(19, 0, 1.4, pink)
	}
}

// readBench kulübeye basışı maç girdisine çevirir.
func (g *Game) readBench(in *[2]sim.Input) {
	hit := g.mouse.clicked(g.benches())
	if f := g.touch.tap; f != nil && hitButton(g.touch.controls(g.view), f.x, f.y) >= 0 {
		return // oyun düğmesi kulübenin üstüne taşınmış olabilir
	}
	if hit >= 0 {
		in[hit].Sub = true
	}
}

// subKeys oyuncu değiştirme tuşlarıdır: 1. ve 2. oyuncu.
var subKeys = [2][]ebiten.Key{{ebiten.KeyR}, {ebiten.KeyEnd, ebiten.KeyInsert}}
