package game

import (
	"cmp"
	"slices"

	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/team"
)

// squadView kadro ekranının durumudur: önce sahada bir yer, sonra oyuncu
// seçilir.
type squadView struct{ slot, page int }

func (g *Game) openSquad() {
	g.clubView.squad = squadView{}
	g.openClub(squadScreen)
	g.clubView.focus = sqSlots
}

const squadPage = 6 // sayfadaki kart sayısı

// Düğme listesinin sırası.
const (
	sqTabs  = 0
	sqSlots = sqTabs + team.SquadCount
	sqShape = sqSlots + sim.TeamSize
	sqAuto  = sqShape + 1
	sqBack  = sqAuto + 1
	sqPrev  = sqBack + 1
	sqNext  = sqPrev + 1
	sqCards = sqNext + 1
)

var shapeNames = [sim.ShapeCount]string{"1-2-1", "2-2", "2-1-1", "1-1-2"}

const boardX, boardY, boardW, boardH = 40.0, 144.0, 600.0, 420.0

// sorted eldeki oyuncular: seçili yere en uygun olan başta.
func (g *Game) sorted() []team.Card {
	role := team.RoleAt(g.club.Squads[g.club.Active].Shape, g.clubView.squad.slot)
	var list []team.Card
	for _, id := range g.club.Owned {
		p, _ := team.Find(id)
		list = append(list, p)
	}
	value := func(p team.Card) int {
		v := p.Overall()
		if p.Role == role {
			v += 100
		}
		return v
	}
	slices.SortFunc(list, func(a, b team.Card) int {
		return cmp.Or(cmp.Compare(value(b), value(a)), cmp.Compare(a.ID, b.ID))
	})
	return list
}

func (g *Game) squadCards() []team.Card {
	list := g.sorted()
	from := min(g.clubView.squad.page*squadPage, len(list))
	return list[from:min(len(list), from+squadPage)]
}

func cardButton(x, y float64) button { return button{x: x, y: y, w: cardW, h: cardH} }

func (g *Game) squadButtons() []button {
	var list []button
	for i := range team.SquadCount {
		list = append(list, button{boardX + float64(i)*203, 80, 194, 50, "", "Kadro " + itoa(i+1)})
	}
	squad := g.club.Squads[g.club.Active]
	for _, p := range squad.Shape.Spots() {
		// Forvetler de kendi yarısındaymış gibi değil, bütün tahtaya yayılır.
		x, y := boardX+50+(p.X-0.03)/0.59*(boardW-100), boardY+p.Y*boardH
		list = append(list, button{x: x - 42, y: y - 56, w: 84, h: 112})
	}
	list = append(list,
		button{40, 584, 290, 56, iconGrid, "Diziliş: " + shapeNames[squad.Shape]},
		button{350, 584, 290, 56, iconShuffle, "En iyi kadro"},
		button{40, 650, 290, 56, iconBack, "Geri"},
		button{700, 650, 120, 56, iconBack, ""},
		button{1060, 650, 120, 56, iconNext, ""})
	for i := range g.squadCards() {
		list = append(list, cardButton(700+float64(i%3)*166, 100+float64(i/3)*226))
	}
	return list
}

func (g *Game) updateSquad() {
	v := &g.clubView
	q := &v.squad
	hit := -1
	v.focus, hit = g.navigate(g.squadButtons(), v.focus)
	if hit < 0 {
		if g.leaving() {
			g.openClub(clubScreen)
		}
		return
	}
	g.sound.blipMove()
	squad := &g.club.Squads[g.club.Active]
	pages := (len(g.club.Owned) + squadPage - 1) / squadPage
	switch {
	case hit < sqSlots:
		g.club.Active = hit - sqTabs
		q.page = 0
	case hit < sqShape:
		q.slot, q.page = hit-sqSlots, 0
		return
	case hit == sqShape:
		squad.Shape = (squad.Shape + 1) % sim.ShapeCount
		q.page = 0
	case hit == sqAuto:
		g.club.AutoFill(g.club.Active)
	case hit == sqBack:
		g.openClub(clubScreen)
		return
	case hit == sqPrev || hit == sqNext:
		q.page = (q.page + pages + (hit-sqPrev)*2 - 1) % pages
		return
	default:
		g.club.Place(g.club.Active, q.slot, g.squadCards()[hit-sqCards].ID)
		q.page = 0
	}
	g.clubChanged()
}

func (g *Game) drawSquad(c canvas) {
	v := &g.clubView
	club := g.club
	squad := club.Squads[club.Active]
	g.title(c, "KADRO")
	c.icon(iconStar, 560, 40, 26, gold)
	c.text("Güç "+itoa(club.Strength(club.Active)), 584, 41, 24, text.AlignStart, white)

	// Saha tahtası
	c.rect(boardX, boardY, boardW, boardH, grassB)
	c.frame(boardX+6, boardY+6, boardW-12, boardH-12, 2, chalk)
	c.line(boardX+boardW*0.78, boardY+6, boardX+boardW*0.78, boardY+boardH-6, 2, chalk)
	c.frame(boardX+6, boardY+boardH/2-90, 90, 180, 2, chalk)

	list := g.squadButtons()
	for i, b := range list {
		lit := g.lit(i, v.focus)
		switch {
		case i < sqSlots:
			g.drawTab(c, b, 20, i-sqTabs == club.Active, lit)
		case i < sqShape:
			slot := i - sqSlots
			p, _ := team.Find(squad.Slots[slot])
			role := team.RoleAt(squad.Shape, slot)
			mx := b.x + b.w/2
			if slot == v.squad.slot {
				c.ring(mx, b.y+b.h/2-8, 48, 4, gold)
			} else if lit {
				c.ring(mx, b.y+b.h/2-8, 48, 3, white)
			}
			c.circle(mx, b.y+84, 20, shadow)
			c.figure(mx, b.y+84, 1.55, cardLook(p, club.Kit))
			c.circle(b.x+14, b.y+20, 15, tierColors[p.Tier()][0])
			c.text(itoa(p.Overall()), b.x+14, b.y+20, 16, text.AlignCenter, white)
			clr := white
			if p.Role != role {
				clr = colorBad // mevkisi dışında
			}
			c.rect(b.x-8, b.y+88, b.w+16, 20, panelBack)
			c.fit(p.Name, mx, b.y+98, 13, b.w+10, text.AlignCenter, clr)
		case i < sqCards:
			b.draw(c, 20, lit)
		default:
			p := g.squadCards()[i-sqCards]
			c.card(b.x, b.y, p, club.Kit, lit)
			if slices.Contains(squad.Slots[:], p.ID) {
				c.circle(b.x+cardW-14, b.y+14, 12, gold)
				c.icon(iconDone, b.x+cardW-14, b.y+14, 16, ink)
			}
		}
	}
	slotRole := team.RoleAt(squad.Shape, v.squad.slot)
	c.text("Seçili yer: "+team.RoleNames[slotRole]+"  -  oyuncu seç", 700, 80, 17, text.AlignStart, gold)
	pages := (len(club.Owned) + squadPage - 1) / squadPage
	c.text(itoa(v.squad.page+1)+" / "+itoa(pages), 940, 678, 20, text.AlignCenter, white)
	if v.focus >= sqCards && v.focus-sqCards < len(g.squadCards()) && !g.touch.active {
		p := g.squadCards()[v.focus-sqCards]
		c.text(team.TraitNotes[p.Trait], 1180, 80, 15, text.AlignEnd, muted)
	}
	c.text("Kırmızı yazı: mevkisi dışında", 350, 678, 15, text.AlignStart, muted)
}

// shopView transfer ekranının durumudur.
type shopView struct {
	role team.Role
	pick int // seçili kartın numarası
}

func (g *Game) openShop() {
	g.clubView.shop = shopView{role: team.Forward}
	g.openClub(shopScreen)
	g.clubView.focus = int(team.Forward)
	g.clubView.shop.pick = g.shopCards()[0].ID
}

const (
	shTabs  = 0
	shBack  = shTabs + 4
	shDeal  = shBack + 1
	shCards = shDeal + 1
)

// shopCards mevkinin bütün oyuncuları; en iyiler başta.
func (g *Game) shopCards() []team.Card {
	var list []team.Card
	for _, p := range team.Pool {
		if p.Role == g.clubView.shop.role {
			list = append(list, p)
		}
	}
	slices.SortStableFunc(list, func(a, b team.Card) int { return cmp.Compare(b.Overall(), a.Overall()) })
	return list
}

func (g *Game) shopButtons() []button {
	var list []button
	icons := [...]icon{iconHand, iconSteal, iconPass, iconShoot}
	for i, name := range team.RoleNames {
		list = append(list, button{40 + float64(i)*210, 76, 200, 50, icons[i], name})
	}
	deal := sign{iconBuy, "Satın al"}
	if g.club.Has(g.clubView.shop.pick) {
		deal = sign{iconSell, "Sat"}
	}
	list = append(list,
		button{40, 644, 200, 60, iconBack, "Geri"},
		button{960, 644, 280, 60, deal.icon, deal.label})
	for i := range g.shopCards() {
		list = append(list, cardButton(74+float64(i%6)*196, 142+float64(i/6)*246))
	}
	return list
}

func (g *Game) updateShop() {
	v := &g.clubView
	hit := -1
	v.focus, hit = g.navigate(g.shopButtons(), v.focus)
	switch {
	case hit < 0:
		if g.leaving() {
			g.openClub(clubScreen)
		}
		return
	case hit < shBack:
		v.shop.role = team.Role(hit - shTabs)
		v.shop.pick = g.shopCards()[0].ID
		v.say("", nil)
	case hit == shBack:
		g.openClub(clubScreen)
	case hit == shDeal:
		g.deal()
		return
	default:
		p := g.shopCards()[hit-shCards]
		// Klavye ve kolda karta ikinci kez basmak alım satım düğmesine götürür.
		if v.shop.pick == p.ID && !g.mouse.click {
			v.focus = shDeal
		}
		v.shop.pick = p.ID
		v.say("", nil)
	}
	g.sound.blipMove()
}

// deal seçili oyuncuyu alır ya da satar.
func (g *Game) deal() {
	v := &g.clubView
	p, _ := team.Find(v.shop.pick)
	var err error
	if g.club.Has(p.ID) {
		err = g.club.Sell(p.ID)
		v.say(p.Name+" satıldı", err)
	} else {
		err = g.club.Buy(p.ID)
		v.say(p.Name+" artık takımında! Kadroya koymayı unutma", err)
	}
	if err == nil {
		g.sound.blipAccept()
		g.clubChanged()
	} else {
		g.sound.blipMove()
	}
}

func (g *Game) drawShop(c canvas) {
	v := &g.clubView
	g.title(c, "TRANSFER")
	for i, b := range g.shopButtons() {
		lit := g.lit(i, v.focus)
		switch {
		case i < shBack:
			g.drawTab(c, b, 20, i-shTabs == int(v.shop.role), lit)
		case i < shCards:
			b.draw(c, 22, lit)
		default:
			p := g.shopCards()[i-shCards]
			c.card(b.x, b.y, p, g.club.Kit, p.ID == v.shop.pick || lit)
			if g.club.Has(p.ID) {
				c.text("Takımında", b.x+cardW/2, b.y+cardH+16, 15, text.AlignCenter, gold)
				continue
			}
			clr := white
			if !g.club.CanPay(p.Price()) {
				clr = colorBad
			}
			s := itoa(p.Price())
			c.text(s, b.x+cardW/2+10, b.y+cardH+16, 17, text.AlignCenter, clr)
			c.icon(iconCoins, b.x+cardW/2-textWidth(s, 17)/2-6, b.y+cardH+15, 17, clr)
		}
	}
	p, _ := team.Find(v.shop.pick)
	trait := team.TraitNotes[p.Trait]
	if p.Trait != 0 {
		trait = team.TraitNames[p.Trait] + ": " + trait
	}
	c.text(p.Name+"  -  "+team.TierNames[p.Tier()]+" "+team.RoleNames[p.Role], 270, 660, 20, text.AlignStart, white)
	if v.note != "" {
		v.drawNote(c, 270, 690, text.AlignStart)
	} else {
		if g.club.Has(p.ID) {
			trait += "   (satış: " + itoa(p.SellPrice()) + ")"
		}
		c.text(trait, 270, 690, 17, text.AlignStart, muted)
	}
}
