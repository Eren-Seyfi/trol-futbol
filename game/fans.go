package game

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/team"
)

const (
	fnItems = 0
	fnChant = fnItems + int(team.ItemCount)
	fnBack  = fnChant + 1
)

var itemIcons = [team.ItemCount]icon{
	team.Scarf: iconHeart, team.Flags: iconFlag, team.Cap: iconCap, team.Whistle: iconBell,
	team.Drum: iconDrum, team.Snare: iconDrum, team.Paint: iconPalette, team.Wig: iconParty, team.Megaphone: iconCrowd,
}

func fansButtons() []button {
	var list []button
	for i := range int(team.ItemCount) {
		list = append(list, button{x: 640 + float64(i%2)*306, y: 90 + float64(i/2)*108, w: 296, h: 100})
	}
	return append(list,
		button{260, 644, 340, 60, iconCrowd, "Tezahürat yaptır"},
		button{40, 644, 200, 60, iconBack, "Geri"})
}

func (g *Game) updateFans() {
	v := &g.clubView
	if g.crowd.chant > 0 {
		g.crowd.update(g)
	}
	hit := -1
	v.focus, hit = g.navigate(fansButtons(), v.focus)
	switch {
	case hit == fnBack || hit < 0 && g.leaving():
		g.crowd.stop(g)
		g.openClub(clubScreen)
	case hit < 0:
	case hit == fnChant:
		g.crowd.start(g, sim.Home, true)
	default:
		item := team.Item(hit - fnItems)
		if g.club.OwnsItem(item) {
			g.club.ToggleItem(item)
		} else if err := g.club.BuyItem(item); err != nil {
			v.say("", err)
			g.sound.blipMove()
			return
		}
		v.say("", nil)
		g.sound.blipAccept()
		g.clubChanged()
	}
}

func (g *Game) drawFans(c canvas) {
	v := &g.clubView
	g.title(c, "TARAFTARLAR")
	c.rect(40, 90, 570, 530, panelBack)
	c.icon(iconCrowd, 66, 116, 22, gold)
	c.text(itoa(g.club.Fans)+" taraftar", 84, 117, 18, text.AlignStart, white)

	// Önizleme: eşyaların hepsi görünsün diye tribündeki tiplerin aynısı.
	side := &g.sides[sim.Home]
	for n, k := range []int{0, 4, 2, 5, 11, kindDrum, 7, 6, 1, kindSnare} {
		l := fanLook(k, side, side.gear)
		dx, lift := 0.0, 0.0
		if k < fanKinds {
			dx, lift, l.pose = g.crowd.act(g, sim.Home, n*7+3, l.gear[team.Flags])
		} else if side.gear[[]team.Item{team.Drum, team.Snare}[k-fanKinds]] {
			lift, l.pose = g.crowd.drumming(g, sim.Home, n, k)
		} else { // davul dolapta
			l.gear[team.Drum], l.gear[team.Snare] = false, false
		}
		c.figure(88+float64(n%5)*104+2*dx, 370+float64(n/5)*225-2.5*lift, 2.3, l)
	}
	if g.crowd.chant > 0 {
		s := sloganText(g.crowd.slogan, g.club.Name)
		c.fit(s, 325, 150, 30, 540, text.AlignCenter, gold)
	}

	list := fansButtons()
	for i := range int(team.ItemCount) {
		b, item, good := list[i], team.Item(i), team.Goods[i]
		back := panelBack
		if g.club.Wears(item) {
			back = buttonBack
		}
		c.rect(b.x, b.y, b.w, b.h, back)
		if g.lit(i, v.focus) {
			c.frame(b.x, b.y, b.w, b.h, 3, gold)
		}
		c.icon(itemIcons[i], b.x+30, b.y+26, 28, gold)
		c.text(good.Name, b.x+56, b.y+26, 22, text.AlignStart, white)
		c.fit(good.Note, b.x+16, b.y+53, 14, b.w-30, text.AlignStart, muted)
		switch {
		case g.club.Wears(item):
			c.icon(iconDone, b.x+26, b.y+80, 20, gold)
			c.text("Tribünde", b.x+44, b.y+81, 17, text.AlignStart, gold)
		case g.club.OwnsItem(item):
			c.text("Dolapta: takmak için seç", b.x+16, b.y+81, 16, text.AlignStart, white)
		default:
			clr := white
			if !g.club.CanPay(good.Price) {
				clr = colorBad
			}
			c.icon(iconCoins, b.x+26, b.y+80, 20, clr)
			c.text(itoa(good.Price), b.x+44, b.y+81, 18, text.AlignStart, clr)
		}
	}
	for i := fnChant; i < len(list); i++ {
		list[i].draw(c, 20, g.lit(i, v.focus))
	}
	v.drawNote(c, 640, 674, text.AlignStart)
}
