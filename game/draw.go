package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/team"
)

// Sahanın tasarım alanındaki sol üst köşesi.
const (
	fieldX = (designW - sim.FieldW) / 2
	fieldY = 88
)

var (
	white      = color.NRGBA{255, 255, 255, 255}
	chalk      = color.NRGBA{255, 255, 255, 190}
	muted      = color.NRGBA{205, 220, 208, 255}
	gold       = color.NRGBA{255, 209, 72, 255}
	ink        = color.NRGBA{16, 28, 22, 255}
	surround   = color.NRGBA{27, 84, 48, 255}
	grassA     = color.NRGBA{52, 138, 70, 255}
	grassB     = color.NRGBA{46, 126, 63, 255}
	shadow     = color.NRGBA{0, 0, 0, 60}
	touchBack  = color.NRGBA{12, 28, 20, 120}
	touchEdge  = color.NRGBA{255, 255, 255, 130}
	dim        = color.NRGBA{8, 20, 14, 175}
	buttonBack = color.NRGBA{44, 78, 58, 255}
	panelBack  = color.NRGBA{12, 28, 20, 235}
	colorBad   = color.NRGBA{255, 122, 104, 255}
	colorCheck = color.NRGBA{170, 186, 174, 255}

	// Yönetilen oyuncunun halkası: 1. oyuncu altın, 2. oyuncu camgöbeği.
	marker     = [2]color.NRGBA{{255, 209, 72, 255}, {110, 240, 255, 255}}
	choiceName = [choiceCount]string{"Maç Yap", "Lig", "İki Kişilik", "Online", "Takımım", "Ses Testi", "Ayarlar"}
	choiceIcon = [choiceCount]icon{iconPlay, iconTrophy, iconDuo, iconGlobe, iconSteal, iconSounds, iconGear}

	// Zorluk seviyeleri; sıraları sim.Difficulty ile aynıdır.
	levelName = [...]string{sim.Easy: "Kolay", sim.Normal: "Orta", sim.Hard: "Zor"}
	levelIcon = [...]icon{sim.Easy: iconEasy, sim.Normal: iconMedium, sim.Hard: iconHard}
)

type particle struct {
	x, y, vx, vy, life float64
	clr                color.NRGBA
}

func (g *Game) burst(t sim.Team) {
	goal := t.TargetGoal()
	for range 130 {
		a, v := rand.Float64()*2*math.Pi, 60+rand.Float64()*380
		s := &g.sides[t]
		clr := []color.NRGBA{s.main(), s.main(), s.trim(), gold}[rand.IntN(4)]
		g.confetti = append(g.confetti, particle{
			fieldX + goal.X, fieldY + goal.Y, math.Cos(a) * v, math.Sin(a) * v, 1 + rand.Float64()*1.4, clr,
		})
	}
}

func (g *Game) updateConfetti() {
	alive := g.confetti[:0]
	for _, p := range g.confetti {
		p.life -= sim.DT
		p.x, p.y = p.x+p.vx*sim.DT, p.y+p.vy*sim.DT
		p.vx, p.vy = p.vx*0.97, p.vy*0.97
		if p.life > 0 {
			alive = append(alive, p)
		}
	}
	g.confetti = alive
}

func (g *Game) Draw(screen *ebiten.Image) {
	c := canvas{screen, g.view}
	if g.closing.open {
		defer g.drawClosing(c)
	}
	screen.Fill(surround)
	g.crowd.draw(g, c)
	field := c.pitch()
	g.pitch.draw(field, drawPitch)
	drawTunnel(field)
	g.drawActors(field)
	drawTunnelRoof(field)
	for _, p := range g.confetti {
		clr := p.clr
		clr.A = uint8(255 * min(1, p.life))
		field.rect(p.x-3, p.y-2, 6, 4, clr)
	}
	switch g.screen {
	case menuScreen:
		g.drawMenu(c)
		return
	case settingsScreen:
		g.drawSettings(c)
		return
	case layoutScreen:
		g.drawLayout(c)
		return
	case soundScreen:
		g.drawSoundTest(c)
		return
	case clubScreen:
		g.drawHub(c)
		return
	case nameScreen:
		g.drawName(c)
		return
	case paintScreen:
		g.drawPaint(c)
		return
	case squadScreen:
		g.drawSquad(c)
		return
	case shopScreen:
		g.drawShop(c)
		return
	case fansScreen:
		g.drawFans(c)
		return
	case onlineScreen:
		g.drawOnline(c)
		return
	case addressScreen:
		g.drawAddress(c)
		return
	case roomScreen:
		g.drawRoom(c)
		return
	case setupScreen:
		g.drawSetup(c)
		return
	case rivalScreen:
		g.drawRival(c)
		return
	case itemsScreen:
		g.drawItems(c)
		return
	case leagueScreen:
		g.drawLeague(c)
		return
	}
	g.crowd.drawBanner(g, c)
	g.drawBenches(c)
	g.drawHUD(c)
	g.drawBooking(c)
	g.drawTools(c)
	g.drawTouch(c)
	g.drawOverlay(c)
}

// Tünelin yarı genişliği ve sahanın üstündeki yüksekliği.
const tunnelHalf, tunnelTop = 42.0, 60.0

var (
	tunnelDark = color.NRGBA{16, 20, 24, 255}
	tunnelRoof = color.NRGBA{92, 104, 112, 255}
)

// drawTunnel futbolcuların sahaya çıktığı tüneldir; kalabalığın ortasında durur.
func drawTunnel(c canvas) {
	const x, w = fieldX + sim.FieldW/2 - tunnelHalf, 2 * tunnelHalf
	c.rect(x-6, fieldY-tunnelTop, w+12, tunnelTop-3, tunnelRoof)
	c.rect(x, fieldY-tunnelTop, w, tunnelTop-3, tunnelDark)
	for k := range 3 { // çıkışa doğru aydınlanan zemin
		h := 10 - 2*float64(k)
		c.rect(x, fieldY-3-h, w, h, color.NRGBA{120, 140, 130, 26})
	}
}

// drawTunnelRoof çatıdır: içeride bekleyenlerin üstünü örter.
func drawTunnelRoof(c canvas) {
	const x, w = fieldX + sim.FieldW/2 - tunnelHalf - 10, 2*tunnelHalf + 20
	c.rect(x, fieldY-tunnelTop-8, w, 30, ink)
	c.rect(x+2, fieldY-tunnelTop-6, w-4, 26, tunnelRoof)
	c.rect(x+2, fieldY-tunnelTop+14, w-4, 6, gold)
}

func drawPitch(c canvas) {
	const stripes = 14
	w := sim.FieldW / stripes
	for i := range stripes {
		clr := grassA
		if i%2 == 1 {
			clr = grassB
		}
		c.rect(fieldX+float64(i)*w, fieldY, w+0.5, sim.FieldH, clr)
	}
	cx, cy := fieldX+sim.FieldW/2, fieldY+sim.FieldH/2
	c.frame(fieldX, fieldY, sim.FieldW, sim.FieldH, 3, chalk)
	c.rect(cx-1.5, fieldY, 3, sim.FieldH, chalk) // line uzun çizginin ucunu bulanıklaştırır
	c.ring(cx, cy, 80, 3, chalk)
	c.circle(cx, cy, 5, chalk)
	for _, left := range []bool{true, false} {
		x := func(d float64) float64 { // kale çizgisinden sahaya doğru d piksel
			if left {
				return fieldX + d
			}
			return fieldX + sim.FieldW - d
		}
		box := func(depth, half float64) {
			c.frame(min(x(0), x(depth)), cy-half, depth, 2*half, 3, chalk)
		}
		box(150, 165)
		box(58, 105)
		c.circle(x(108), cy, 4, chalk)
		// Ağ
		nx := min(x(0), x(-sim.GoalDepth))
		top := fieldY + sim.GoalTop
		c.rect(nx, top, sim.GoalDepth, 2*sim.GoalHalf, color.NRGBA{0, 0, 0, 70})
		net := color.NRGBA{255, 255, 255, 75}
		for d := 0.0; d <= sim.GoalDepth; d += 9.5 {
			c.line(nx+d, top, nx+d, top+2*sim.GoalHalf, 1, net)
		}
		for d := 0.0; d <= 2*sim.GoalHalf; d += 10 {
			c.line(nx, top+d, nx+sim.GoalDepth, top+d, 1, net)
		}
		c.frame(nx, top, sim.GoalDepth, 2*sim.GoalHalf, 2, white)
	}
	for _, p := range sim.Posts {
		c.circle(fieldX+p.X, fieldY+p.Y, sim.PostR, white)
	}
}

func (g *Game) drawActors(c canvas) {
	m := g.match
	g.drawSight(c)
	g.drawLitter(c)
	for i := range m.Players {
		if m.Players[i].Out == sim.Gone {
			continue
		}
		p := m.Players[i].Pos
		c.circle(fieldX+p.X+4, fieldY+p.Y+6, sim.PlayerR, shadow)
	}
	for t, i := range m.Controlled {
		if i >= 0 && m.Players[i].Out != sim.Gone {
			p := m.Players[i].Pos
			c.ring(fieldX+p.X, fieldY+p.Y, sim.PlayerR+7, 3, g.mark(sim.Team(t)))
		}
	}
	for i := range m.Players {
		p := &m.Players[i]
		if p.Out != sim.Gone {
			drawPlayer(c, p, &g.sides[p.Team], g.card(p), g.ticks)
		}
	}
	for i := range m.Players { // numara; top kimdeyse onun adı
		p := &m.Players[i]
		if p.Out == sim.Gone {
			continue
		}
		x, y := fieldX+p.Pos.X, fieldY+p.Pos.Y+25
		if p.Yellow > 0 { // gördüğü kart numarasının yanında durur
			card := cardColors[sim.YellowCard]
			if p.Out == sim.Leaving {
				card = cardColors[sim.RedCard]
			}
			c.rect(x+9, y-5, 7, 10, ink)
			c.rect(x+10, y-4, 5, 8, card)
		}
		if name := g.card(p).Name; i == m.Owner && name != "" && g.screen == matchScreen {
			c.text(name, x+1, y+3, 14, text.AlignCenter, ink)
			c.text(name, x, y+2, 14, text.AlignCenter, white)
			continue
		}
		c.text(strconv.Itoa(p.Who+1), x, y, 11, text.AlignCenter, white)
	}
	g.drawReferee(c)
	g.drawRunners(c)
	b := m.Ball.Pos
	x, y := fieldX+b.X, fieldY+b.Y
	c.circle(x+3, y+4, sim.BallR, shadow)
	c.circle(x, y, sim.BallR+1, ink)
	c.circle(x, y, sim.BallR, white)
	// Dönen benek: topun yuvarlandığı hissini verir.
	s, co := math.Sincos((b.X + b.Y) / 14)
	c.circle(x+co*3, y+s*3, 2.4, ink)

	for t, i := range m.Controlled {
		power := m.Charge[t]
		if i < 0 || power == 0 {
			continue
		}
		p := m.Players[i].Pos
		px, py := fieldX+p.X-24, fieldY+p.Y-36
		c.rect(px-2, py-2, 52, 10, ink)
		clr := color.NRGBA{uint8(90 + 165*power), uint8(225 - 150*power), 70, 255}
		c.rect(px, py, 48*power, 6, clr)
	}
	g.drawFlying(c)
}

// card oyuncunun kartıdır; kurmaca rakiplerin kartı boştur.
func (g *Game) card(p *sim.Player) team.Card {
	return g.sides[p.Team].cards[p.Who]
}

func drawPlayer(c canvas, p *sim.Player, s *side, card team.Card, ticks int) {
	x, y := fieldX+p.Pos.X, fieldY+p.Pos.Y
	f := p.Facing
	sx, sy := -f.Y, f.X // omuz yönü
	body, pattern := s.main(), s.kit.Pattern
	if p.Keeper() {
		body, pattern = paletteColor(s.kit.Keeper), team.Plain
	}
	if card.Name == "" {
		card = stranger(p.Who)
	}
	skin, hair := skins[card.Skin], hairs[card.Hair]
	if p.Hurt > 0 {
		defer drawPlaster(c, x+14, y-15)
	}
	if p.Down > 0 {
		drawDown(c, p, body, s.trim(), skin, hair, ticks)
		return
	}

	// Ayaklar koşu hızına göre ileri geri gider.
	stride := math.Sin(float64(ticks)*0.35+float64(p.Slot)) * min(1, p.Vel.Len()/150) * 10
	if p.Lunge > 0 {
		stride = 14
	}
	for _, side := range []float64{-1, 1} {
		k := -side * stride
		c.circle(x+sx*5*side+f.X*(k+2), y+sy*5*side+f.Y*(k+2), 4.5, ink)
	}
	c.capsule(x-sx*8, y-sy*8, x+sx*8, y+sy*8, 15, darker(body))
	c.capsule(x-sx*7.5, y-sy*7.5, x+sx*7.5, y+sy*7.5, 12, body)
	// Desen yukarıdan omuzlarda görünür.
	trim := s.trim()
	switch pattern {
	case team.Stripes:
		for _, d := range []float64{-9, 0, 9} {
			c.line(x+sx*d-f.X*5, y+sy*d-f.Y*5, x+sx*d+f.X*5, y+sy*d+f.Y*5, 3, trim)
		}
	case team.Hoops:
		c.line(x-sx*11, y-sy*11, x+sx*11, y+sy*11, 4, trim)
	case team.Halves:
		c.capsule(x+sx*3, y+sy*3, x+sx*7.5, y+sy*7.5, 12, trim)
	case team.Sash:
		c.line(x-sx*10-f.X*5, y-sy*10-f.Y*5, x+sx*10+f.X*5, y+sy*10+f.Y*5, 4, trim)
	}
	c.circle(x+sx*13, y+sy*13, 3.5, skin)
	c.circle(x-sx*13, y-sy*13, 3.5, skin)
	c.circle(x+f.X*2, y+f.Y*2, 6.5, skin)
	c.circle(x-f.X*0.5, y-f.Y*0.5, 6, hair)
	if p.Stun > 0 {
		for i := range 3 {
			s, co := math.Sincos(float64(ticks)*0.15 + float64(i)*2.09)
			c.circle(x+co*13, y-16+s*4, 2.2, gold)
		}
	}
}

// stranger adı olmayan oyuncunun numarasına göre görünüşüdür.
func stranger(slot int) team.Card {
	return team.Card{Skin: (slot*2 + 1) % team.Skins, Hair: (slot*3 + 1) % team.Hairs, Cut: slot % team.Cuts}
}

// drawScore skor tabelasını çizer.
func (g *Game) drawScore(c canvas) {
	m := g.match
	const cx, y = designW / 2, 42
	c.rect(cx-250, 14, 500, 56, panelBack)
	for i := range g.sides {
		s, dir, align := &g.sides[i], float64(2*i-1), text.AlignStart
		if i == 1 {
			align = text.AlignEnd
		}
		c.rect(cx+dir*246-4, 14, 8, 56, s.main())
		c.image(s.logo, cx+dir*220-18, y-18, 36, 36)
		c.fit(s.name, cx+dir*196, y, 20, 84, align, white)
	}
	c.text(strconv.Itoa(m.Score[0]), cx-84, y, 36, text.AlignCenter, gold)
	c.text(strconv.Itoa(m.Score[1]), cx+84, y, 36, text.AlignCenter, gold)
	left := int(math.Ceil(m.HalfLength - m.Clock))
	c.text(fmt.Sprintf("%d:%02d", left/60, left%60), cx, y-9, 24, text.AlignCenter, white)
	half := fmt.Sprintf("%d. devre", m.Half)
	switch n := m.Rules.Halves; {
	case n == 1:
		half = "Tek devre"
	case n > 2:
		half = fmt.Sprintf("Devre %d / %d", m.Half, n)
	}
	if m.Rules.Goals > 0 {
		half += fmt.Sprintf(", %d gol", m.Rules.Goals)
	}
	clr := muted
	if m.Rules.Crazy {
		half, clr = half+", trol modu", gold
	}
	c.fit(half, cx, y+15, 13, 128, text.AlignCenter, clr)
}

func (g *Game) drawHUD(c canvas) {
	m := g.match
	g.drawScore(c)
	const cx = designW / 2
	you := g.you()
	if you == sim.Home {
		g.drawStamina(c, you, fieldX)
	}
	trick := ""
	if g.tricksOn() {
		trick = "Q: tekme/çalım   "
	}
	system := "Esc: duraklat   N: sesi kapat"
	if g.sound == nil {
		system = "Esc: duraklat   Ses yok"
	} else if g.sound.muted {
		system = "Esc: duraklat   N: sesi aç"
	}
	const right = fieldX + sim.FieldW
	if g.net.live {
		if you == sim.Away {
			g.drawStamina(c, you, right-staminaW)
		}
		if !g.touch.active {
			c.text("Space: şut/kap   E: pas/değiştir   Shift: depar   R: yedek   "+trick+strings.Replace(system, "duraklat", "menü", 1), cx, 705, 14, text.AlignCenter, muted)
		}
		return
	}
	if g.touch.active { // tuş adları yerine ekrandaki düğmeler var
		if g.humans == 2 {
			g.drawStamina(c, sim.Away, right-staminaW)
		} else {
			c.text("Zorluk: "+levelName[g.set.Level], right, 32, 15, text.AlignEnd, white)
		}
		return
	}
	if g.humans == 2 {
		g.drawStamina(c, sim.Away, right-staminaW)
		left, rightKeys := "WASD   Space: şut/kap   E: pas   Sol Shift: depar", "Oklar   Enter: şut/kap   Backspace: pas   Sağ Shift: depar"
		if g.tricksOn() {
			left, rightKeys = left+"   Q: hile", rightKeys+"   Sağ Ctrl: hile"
		}
		c.fit(left, fieldX, 705, 14, 430, text.AlignStart, marker[0])
		c.text(system, cx, 705, 14, text.AlignCenter, muted)
		c.fit(rightKeys, right, 705, 14, 430, text.AlignEnd, marker[1])
		return
	}
	c.text("Zorluk: "+levelName[g.set.Level], right, 32, 15, text.AlignEnd, white)
	c.text(system, right, 54, 13, text.AlignEnd, muted)
	hint := "Space: top kap   E: oyuncu değiştir   Shift: depar   R: yedek"
	if m.Owner >= 0 && m.Owner == m.Controlled[sim.Home] {
		hint = "Space: şut (basılı tut)   E: pas   Shift: depar"
	}
	if g.tricksOn() {
		if hint += "   Q: tekme"; m.Owner >= 0 && m.Owner == m.Controlled[sim.Home] {
			hint = strings.Replace(hint, "tekme", "çalım", 1)
		}
	}
	c.text(hint, cx, 705, 14, text.AlignCenter, muted)
}

const staminaW = 180

// mark takımın yönettiği oyuncunun halka rengidir. Online maçta seninki,
// hangi tarafta olursan ol altındır.
func (g *Game) mark(t sim.Team) color.NRGBA {
	if g.net.live && g.you() == sim.Away {
		t = t.Other()
	}
	return marker[t]
}

func (g *Game) drawStamina(c canvas, t sim.Team, x float64) {
	m := g.match
	i := m.Controlled[t]
	if i < 0 {
		return
	}
	st := m.Players[i].Stamina
	name := "Enerji"
	if card := g.card(&m.Players[i]); card.Name != "" {
		name = card.Name
	}
	c.fit(name, x, 30, 16, staminaW, text.AlignStart, white)
	c.rect(x, 46, staminaW, 12, panelBack)
	clr := g.mark(t)
	if st < 0.25 {
		clr = color.NRGBA{235, 90, 70, 255}
	}
	c.rect(x+2, 48, (staminaW-4)*st, 8, clr)
}

func (g *Game) drawOverlay(c canvas) {
	m := g.match
	score := fmt.Sprintf("%d - %d", m.Score[0], m.Score[1])
	switch {
	case g.closing.open: // onay penceresi aynı yerde
	case g.paused:
		title := "DURAKLATILDI"
		if g.padLost {
			title = "KOL KOPTU"
		}
		if g.net.live {
			title = "MAÇ SÜRÜYOR"
		}
		panel(c, title, score, "", g.buttons())
		pad := "A: devam   Y: ayarlar   Geri: ana menü"
		if g.league {
			pad = "A: devam   Y: ayarlar   Geri: maçtan çık"
			c.text("Çıkarsan 3-0 hükmen yenilirsin", designW/2, 400, 18, text.AlignCenter, colorBad)
		}
		g.drawPanelButtons(c, pad)
	case m.Phase == sim.FullTime:
		win, lose := "KAZANDIN!", "KAYBETTİN"
		if g.humans == 2 {
			win, lose = g.sides[0].name+" KAZANDI!", g.sides[1].name+" KAZANDI!"
		}
		title := "BERABERE"
		if you := g.you(); m.Score[you] > m.Score[you.Other()] {
			title = win
		} else if m.Score[you] < m.Score[you.Other()] {
			title = lose
		}
		panel(c, title, score, "", g.buttons())
		g.drawGoals(c)
		if g.net.live {
			c.text(g.rematchNote(), designW/2, 400, 18, text.AlignCenter, gold)
		}
		pad := "A: tekrar oyna   Geri: ana menü"
		if g.league {
			pad = "A: puan tablosu   Geri: ana menü"
		}
		g.drawPanelButtons(c, pad)
		if g.humans == 1 && !g.net.live {
			s := "+" + itoa(g.reward.Coins)
			fans := strconv.Itoa(g.reward.Fans) + " taraftar"
			if g.reward.Fans > 0 {
				fans = "+" + fans
			}
			c.icon(iconCoins, designW/2-110, 402, 20, gold)
			c.text(s, designW/2-94, 403, 18, text.AlignStart, gold)
			c.icon(iconCrowd, designW/2+6, 402, 20, gold)
			c.text(fans, designW/2+22, 403, 18, text.AlignStart, gold)
		}
	case m.Phase == sim.HalfTime:
		panel(c, "DEVRE ARASI", score, fmt.Sprintf("%d. devre birazdan başlıyor", m.Half+1), nil)
	case m.Phase == sim.GoalScored:
		y := 250 + 6*math.Sin(float64(g.ticks)*0.2)
		c.text("GOL!", designW/2+4, y+5, 120, text.AlignCenter, ink)
		c.text("GOL!", designW/2, y, 120, text.AlignCenter, gold)
		c.text(g.scorer, designW/2+2, y+88, 40, text.AlignCenter, ink)
		c.text(g.scorer, designW/2, y+86, 40, text.AlignCenter, white)
	case m.Phase == sim.Entrance:
		how := "Geçmek için Space'e bas"
		switch {
		case g.humans == 2 || g.net.live:
			how = "Geçmek için ikiniz de şuta basın"
		case g.touch.active:
			how = "Geçmek için büyük düğmeye bas"
		case len(g.pads.ids) > 0:
			how = "Geçmek için şuta bas"
		}
		c.rect(designW/2-250, 560, 500, 78, panelBack)
		c.rect(designW/2-250, 560, 500, 4, gold)
		c.text("Takımlar sahaya çıkıyor", designW/2, 590, 28, text.AlignCenter, white)
		c.text(how, designW/2, 620, 16, text.AlignCenter, muted)
	case m.Phase == sim.Kickoff:
		c.text("Hazır ol!", designW/2+2, 203, 44, text.AlignCenter, ink)
		c.text("Hazır ol!", designW/2, 200, 44, text.AlignCenter, white)
	}
}

// drawPanelButtons panelin düğmelerini, kol bağlıysa kol tuşlarını da çizer.
func (g *Game) drawPanelButtons(c canvas, pad string) {
	list := g.buttons()
	over := g.mouse.over(list)
	for i, b := range list {
		b.label = g.plain(b.label)
		b.draw(c, g.ui().size(18, 26), i == over)
	}
	if len(list) > 0 && len(g.pads.ids) > 0 && !g.touch.active {
		c.text(pad, designW/2, list[0].y+list[0].h+17, 15, text.AlignCenter, muted)
	}
}

// panel ortadaki bilgi kutusudur; düğmeleri içine alacak kadar büyür.
func panel(c canvas, title, score, hint string, list []button) {
	c.dim()
	half, bottom := 280.0, 500.0
	for _, b := range list {
		half, bottom = max(half, designW/2-b.x+26), max(bottom, b.y+b.h+30)
	}
	c.rect(designW/2-half, 220, 2*half, bottom-220, panelBack)
	c.rect(designW/2-half, 220, 2*half, 6, gold)
	c.fit(title, designW/2, 268, 46, 520, text.AlignCenter, white)
	c.text(score, designW/2, 345, 68, text.AlignCenter, gold)
	c.text(hint, designW/2, 455, 20, text.AlignCenter, muted)
}

func (g *Game) drawMenu(c canvas) {
	c.dim()
	const cx = designW / 2
	c.text("FUTBOL", cx+4, 99, 104, text.AlignCenter, ink)
	c.text("FUTBOL", cx, 95, 104, text.AlignCenter, white)
	if g.club.Test {
		c.text("TEST MODU: para ve enerji sınırsız, her şey açık", cx, 170, 20, text.AlignCenter, gold)
	} else {
		c.text("Bilgisayara, gerçek takımlara ya da arkadaşına karşı oyna", cx, 170, 20, text.AlignCenter, muted)
	}
	list := menuButtons(g.ui())
	for i, b := range list {
		// İkonlar alt alta hizalı dursun diye yazının yanına değil sola çizilir.
		mark, clr := b.icon, gold
		if i == g.choice {
			clr = ink
		}
		b.icon = ""
		b.draw(c, g.ui().size(21, 32), i == g.choice)
		c.icon(mark, b.x+b.h*0.8, b.y+b.h/2, b.h*0.3+12, clr)
	}
	if g.touch.active {
		if last := list[len(list)-1]; last.y+last.h < 630 { // büyük düğmeler yazıya yer bırakmaz
			c.text(touchHelp(g.choice, len(g.pads.ids), g.touch.mirror), cx, 664, 18, text.AlignCenter, white)
		}
		return
	}
	keys := "Fare veya Enter: başla   Yukarı / Aşağı: seç   F11: tam ekran   N: ses"
	if canQuit {
		keys += "   Esc: çık"
	}
	c.text(keys, cx, 495, 17, text.AlignCenter, white)

	c.text(g.pads.status(g.choice == choiceTwoPlayer), cx, 513, 14, text.AlignCenter, gold)

	rows := [][3]string{
		{"TUŞ", "TOP SENDEYKEN", "TOP RAKİPTEYKEN"},
		{"WASD / Oklar", "Hareket", "Hareket"},
		{"Space", "Şut (basılı tut: daha sert)", "Top kap"},
		{"E", "Pas", "Oyuncu değiştir"},
		{"Shift", "Depar", "Depar"},
	}
	if g.choice == choiceTwoPlayer {
		rows = [][3]string{
			{"", "1. OYUNCU (" + g.club.Name + ")", "2. OYUNCU"},
			{"Hareket", "WASD", "Oklar"},
			{"Şut / Top kap", "Space", "Enter"},
			{"Pas / Değiştir", "E", "Backspace"},
			{"Depar", "Sol Shift", "Sağ Shift"},
		}
	}
	if len(g.pads.ids) > 0 {
		c.text("Kol: sol çubuk hareket   A: pas/değiştir   B veya X: şut/top kap   RT veya RB: depar   Start: duraklat",
			cx, 704, 15, text.AlignCenter, white)
	}
	c.rect(cx-330, 523, 660, 165, panelBack)
	for i, r := range rows {
		y, clr := 546+float64(i)*29, white
		if i == 0 {
			clr = gold
		}
		c.text(r[0], cx-305, y, 16, text.AlignStart, clr)
		c.text(r[1], cx-140, y, 16, text.AlignStart, clr)
		c.text(r[2], cx+115, y, 16, text.AlignStart, clr)
	}
}

// touchHelp menünün altındaki dokunmatik açıklamadır.
func touchHelp(choice, pads int, mirror bool) string {
	if choice == choiceTwoPlayer && pads == 0 {
		return "İki kişilik maç için 2. oyuncuya bir oyun kolu bağla"
	}
	if mirror {
		return "Sağda parmağını sürükle: hareket   Soldaki düğmeler: şut, pas, depar\nŞutu basılı tutarsan top daha sert gider"
	}
	return "Solda parmağını sürükle: hareket   Sağdaki düğmeler: şut, pas, depar\nŞutu basılı tutarsan top daha sert gider"
}
