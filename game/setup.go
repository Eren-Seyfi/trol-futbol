package game

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/team"
)

// savedRules saklanabilecek maç ayarı sayısıdır; "Varsayılan" buna dahil değil.
const savedRules = 6

// ruleRow maç kurma ekranında bir kuralın satırıdır.
type ruleRow struct {
	icon       icon
	name, note string
	options    []int
	text       func(int) string
	at         func(*sim.Rules) *int
}

var ruleRows = []ruleRow{
	{iconDuo, "Oyuncu sayısı", "Takım başına, kaleci dahil", []int{2, 3, 4, 5, 6, 7}, versus,
		func(r *sim.Rules) *int { return &r.Players }},
	{iconFlag, "Devre sayısı", "Maçın kaç devrede biteceği", []int{1, 2, 3, 4, 5}, strconv.Itoa,
		func(r *sim.Rules) *int { return &r.Halves }},
	{iconTimer, "Devre süresi", "Bir devrenin uzunluğu", []int{30, 60, 90, 120, 180, 300, 600}, minutes,
		func(r *sim.Rules) *int { return &r.Seconds }},
	{iconShoot, "Gol sınırı", "Bu gole ilk ulaşan kazanır, maç hemen biter", []int{0, 1, 2, 3, 5, 7, 10}, goalText,
		func(r *sim.Rules) *int { return &r.Goals }},
	{iconBomb, "Olay arası", "Saha boşalınca yenisi bu kadar sonra gelir", []int{1, 2, 4, 6, 8, 10, 15, 20, 30, 60}, pause,
		func(r *sim.Rules) *int { return &r.Wait }},
}

// waitRow yalnızca trol modunda görünen son satırdır.
const waitRow = 4

func pause(sec int) string { return strconv.Itoa(sec) + " sn" }

// next by yönündeki sıradaki seçenektir; yoksa false döner. Listede olmayan
// (elle yazılmış) değerden de en yakın seçeneğe geçilir.
func (w ruleRow) next(r *sim.Rules, by int) (int, bool) {
	now := *w.at(r)
	if by > 0 {
		i := slices.IndexFunc(w.options, func(v int) bool { return v > now })
		return w.options[max(0, i)], i >= 0
	}
	for _, v := range slices.Backward(w.options) {
		if v < now {
			return v, true
		}
	}
	return now, false
}

// versus kişi sayısının söylenişidir: "5'e 5".
func versus(n int) string {
	suffix := "e"
	switch n {
	case 2, 7:
		suffix = "ye"
	case 6:
		suffix = "ya"
	}
	return fmt.Sprintf("%d'%s %d", n, suffix, n)
}

func minutes(sec int) string {
	if sec < 60 {
		return fmt.Sprintf("%d sn", sec)
	}
	return strings.Replace(strconv.FormatFloat(float64(sec*10/60)/10, 'f', -1, 64), ".", ",", 1) + " dk"
}

func goalText(n int) string {
	if n == 0 {
		return "Yok"
	}
	return fmt.Sprintf("%d gol", n)
}

// rulesText maç ayarlarının tek satırlık özetidir.
func rulesText(r sim.Rules) string {
	s := fmt.Sprintf("%s, %d x %s", versus(r.Players), r.Halves, minutes(r.Seconds))
	if r.Goals > 0 {
		s += fmt.Sprintf(", %d golde biter", r.Goals)
	}
	if r.Crazy {
		s += ", trol modu"
		if n := r.PickCount(); r.Banned != 0 && n > 0 {
			s += fmt.Sprintf(" (%d seçenek)", n)
		} else if n == 0 {
			s += " (sakin)"
		}
		if r.Wait != 0 && r.Wait != sim.EventWait {
			s += fmt.Sprintf(", %d sn arayla", r.Wait)
		}
	}
	return s
}

// setupView maç kurma ekranının durumudur.
type setupView struct {
	online bool // oda kuruluyor; değilse bu cihazda maç
	focus  int
	note   string
	bad    bool
}

func (g *Game) openSetup(online bool) {
	g.screen, g.setup = setupScreen, setupView{online: online, focus: setupStart}
}

// Düğme sırası: önce her kuralın - ve + düğmesi, sonra aşağıdakiler, en sonda
// "Varsayılan" ile kayıtlı ayarlar.
const (
	setupSave = 2*(waitRow+1) + iota
	setupDelete
	setupBack
	setupStart
	setupRival
	setupLevel // üç zorluk düğmesi
	setupCrazy = setupLevel + len(levelName)
	setupItems = setupCrazy + 1 // yalnızca trol modu açıkken görünür
	setupList  = setupItems + 1
)

const (
	setupX, setupW       = 490.0, 750.0
	setupTop             = 88.0
	setupLeft, setupWide = 40.0, 420.0
)

// setupRows ekrandaki satırların yeridir: varsa rakip ve zorluk, sonra
// kurallar. Satır azsa yükselirler; rival ya da level -1 ise o satır yoktur.
type setupRows struct {
	rival, level, rules int
	count               int // görünen kural satırı
	step                float64
}

func (g *Game) setupRows() setupRows {
	r := setupRows{rival: -1, level: -1}
	if !g.setup.online {
		r.rival, r.rules = 0, 1
		if g.choice != choiceTwoPlayer {
			r.level, r.rules = 1, 2
		}
	}
	if r.count = waitRow; g.set.Rules.Crazy {
		r.count++
	}
	r.step = min(96, 426/float64(r.rules+r.count))
	return r
}

func (r setupRows) y(i int) float64 { return setupTop + float64(i)*r.step }
func (r setupRows) h() float64      { return r.step - 8 }

// key satırın sağındaki alanı n parçaya bölen düğmelerin i'incisidir.
func (r setupRows) key(row, i, n int) button {
	const room, gap = 372.0, 6.0
	w := (room+gap)/float64(n) - gap
	return button{x: setupX + setupW - 8 - room + float64(i)*(w+gap), y: r.y(row) + 6, w: w, h: r.h() - 12}
}

// presets listede görünen ayarlardır; ilki her zaman varsayılandır.
func (g *Game) presets() []sim.Rules {
	list := []sim.Rules{sim.DefaultRules}
	for _, r := range g.set.Saved {
		if r != (sim.Rules{}) {
			list = append(list, r)
		}
	}
	return list
}

func (g *Game) setupButtons() []button {
	var list []button
	rows := g.setupRows()
	for i := range ruleRows {
		if i >= rows.count { // olmayan satırın düğmeleri boş durur
			list = append(list, button{}, button{})
			continue
		}
		// Beşe bölünen alanın iki ucu; ortada değer yazar.
		minus, plus := rows.key(rows.rules+i, 0, 5), rows.key(rows.rules+i, 4, 5)
		minus.icon, plus.icon = iconMinus, iconPlus
		list = append(list, minus, plus)
	}
	start := button{setupX, 632, setupW, 72, iconPlay, "Maça başla"}
	if g.setup.online {
		start.icon, start.label = iconDone, "Odayı kur"
	}
	list = append(list,
		button{setupX, 542, setupW/2 - 6, 56, iconStar, "Bu ayarı kaydet"},
		button{setupX + setupW/2 + 6, 542, setupW/2 - 6, 56, iconTrash, "Kaydı sil"},
		button{setupLeft, 632, setupWide, 72, iconBack, "Geri"},
		start)
	// Olmayan satırın düğmesi boş durur ki sıra numaraları değişmesin.
	extra := make([]button, 1+len(levelName))
	if rows.rival >= 0 {
		extra[0] = rows.key(rows.rival, 0, 1)
	}
	if rows.level >= 0 {
		for i, name := range levelName {
			b := rows.key(rows.level, i, len(levelName))
			b.icon, b.label = levelIcon[i], name
			extra[1+i] = b
		}
	}
	list = append(list, extra...)
	crazy := "Trol modu: kapalı"
	if g.set.Rules.Crazy {
		crazy = "TROL MODU: AÇIK"
	}
	items := button{}
	if g.set.Rules.Crazy {
		items = button{setupX + 220, 14, 262, 62, iconGrid, "Neler olsun: " + picksText(g.set.Rules)}
	}
	list = append(list, button{setupX + setupW - 260, 14, 260, 62, iconBomb, crazy}, items)
	for i := range g.presets() {
		list = append(list, button{x: setupLeft, y: setupTop + float64(i)*74, w: setupWide, h: 66})
	}
	return list
}

// savedAt seçili ayarın kayıtlardaki yeridir; kayıtlı değilse -1.
func (g *Game) savedAt() int { return slices.Index(g.set.Saved[:], g.set.Rules) }

// canSave seçili ayar kaydedilebiliyorsa boş, değilse nedenini döner.
func (g *Game) canSave() string {
	switch list := g.presets(); {
	case slices.Contains(list, g.set.Rules):
		return "Bu ayar zaten listede"
	case len(list) > savedRules:
		return "Yer kalmadı: önce bir kaydı seçip sil"
	}
	return ""
}

func (g *Game) updateSetup() {
	v := &g.setup
	hit := -1
	v.focus, hit = g.navigate(g.setupButtons(), v.focus)
	if hit < 0 {
		if g.leaving() {
			g.closeSetup()
		}
		return
	}
	v.note, v.bad = "", false
	g.sound.blipAccept()
	switch {
	case hit < setupSave:
		row := ruleRows[hit/2]
		if n, ok := row.next(&g.set.Rules, hit%2*2-1); ok {
			*row.at(&g.set.Rules) = n
		}
		if hit/2 == waitRow {
			g.set.Wait = g.set.Rules.Wait
		}
	case hit == setupSave:
		if v.note = g.canSave(); v.note != "" {
			v.bad = true
			return
		}
		g.set.Saved[len(g.presets())-1] = g.set.Rules
		v.note = "Kaydedildi: soldaki listeden seçebilirsin"
	case hit == setupDelete:
		i := g.savedAt()
		if i < 0 {
			v.note, v.bad = "Silmek için soldan kayıtlı bir ayar seç", true
			return
		}
		copy(g.set.Saved[i:], g.set.Saved[i+1:])
		g.set.Saved[savedRules-1] = sim.Rules{}
		v.note = "Kayıt silindi"
	case hit == setupBack:
		g.closeSetup()
		return
	case hit == setupStart:
		if v.online {
			g.screen = onlineScreen
			g.createRoom()
		} else {
			g.startMatch()
		}
		return
	case hit == setupRival && g.league:
		v.note, v.bad = "Lig maçında rakibi fikstür belirler", true
		return
	case hit == setupRival:
		g.openRival()
		return
	case hit == setupCrazy:
		if g.setCrazy(!g.set.Rules.Crazy); g.set.Rules.Crazy {
			v.note = "Eşya yağar, taraftar sahaya dalar, tekme ve çalım serbest!"
		}
	case hit == setupItems:
		g.openItems()
		return
	case hit < setupCrazy:
		g.set.Level = hit - setupLevel
	default:
		if g.set.Rules = g.presets()[hit-setupList]; g.set.Rules.Crazy {
			g.set.Banned, g.set.Wait = g.set.Rules.Banned, g.set.Rules.Wait
		}
	}
	g.saveSettings()
}

func (g *Game) closeSetup() {
	if g.setup.online {
		g.screen = onlineScreen
	} else if g.league {
		g.openLeague()
	} else {
		g.openMenu()
	}
}

func (g *Game) drawSetup(c canvas) {
	v, r := &g.setup, g.set.Rules
	c.dim()
	c.text("MAÇ AYARLARI", setupLeft, 44, 42, text.AlignStart, white)
	what := "Bilgisayara karşı"
	if v.online {
		what = "Online oda"
	} else if g.league {
		what = fmt.Sprintf("Lig, %d. hafta", g.club.League.Week()+1)
	} else if g.choice == choiceTwoPlayer {
		what = choiceName[choiceTwoPlayer]
	}
	c.text(what, setupX, 46, 24, text.AlignStart, gold)

	list, rows := g.setupButtons(), g.setupRows()
	line := func(i int, mark icon, name, note string) {
		y, h := rows.y(i), rows.h()
		c.rect(setupX, y, setupW, h, panelBack)
		c.icon(mark, setupX+40, y+h/2, 32, gold)
		c.text(name, setupX+74, y+h*0.35, 23, text.AlignStart, white)
		c.fit(note, setupX+74, y+h*0.73, 14, 290, text.AlignStart, muted)
	}
	g.drawTab(c, list[setupCrazy], 22, r.Crazy, v.focus == setupCrazy)
	if r.Crazy {
		list[setupItems].draw(c, 22, g.lit(setupItems, v.focus))
	}
	if rows.rival >= 0 {
		note := "Gerçek takımlardan birini seç"
		if g.league {
			note = "Lig fikstüründeki rakibin"
		}
		line(rows.rival, iconTrophy, "Rakip", note)
		b := list[setupRival]
		b.draw(c, 0, g.lit(setupRival, v.focus))
		name, pic, clr := "Rastgele", (*ebiten.Image)(nil), white
		if t, ok := team.FindRival(g.rivalName()); ok {
			name, pic = t.Name, g.rivalView.picture(t)
		}
		if g.lit(setupRival, v.focus) {
			clr = ink
		}
		side := b.h - 12
		if pic == nil {
			c.icon(iconShuffle, b.x+14+side/2, b.y+b.h/2, 30, clr)
		} else {
			c.emblem(pic, b.x+14, b.y+6, side)
		}
		c.fit(name, b.x+b.w/2+10, b.y+b.h/2, 24, b.w-2*side-60, text.AlignCenter, clr)
		if !g.league {
			c.icon(iconNext, b.x+b.w-26, b.y+b.h/2, 24, clr)
		}
	}
	if rows.level >= 0 {
		line(rows.level, iconSpeed, "Zorluk", "Zor maç daha çok para kazandırır")
		for i := range levelName {
			g.drawTab(c, list[setupLevel+i], 20, i == g.set.Level, v.focus == setupLevel+i)
		}
	}
	for i, row := range ruleRows[:rows.count] {
		y := rows.y(rows.rules + i)
		line(rows.rules+i, row.icon, row.name, row.note)
		minus, plus := list[2*i], list[2*i+1]
		c.text(row.text(*row.at(&r)), (minus.x+plus.x+plus.w)/2, y+rows.h()/2, 26, text.AlignCenter, gold)
		for k, b := range []button{minus, plus} {
			_, ok := row.next(&r, 2*k-1)
			g.drawMaybe(c, b, 34, 2*i+k, ok)
		}
	}
	total := "En çok " + minutes(r.Halves*r.Seconds) + " sürer"
	if r.Goals == 0 {
		total = "Toplam " + minutes(r.Halves*r.Seconds) + " sürer"
	}
	c.text(total, setupX+setupW/2, 522, 19, text.AlignCenter, white)
	g.drawMaybe(c, list[setupSave], 22, setupSave, g.canSave() == "")
	g.drawMaybe(c, list[setupDelete], 22, setupDelete, g.savedAt() >= 0)
	clr := gold
	if v.bad {
		clr = colorBad
	}
	c.text(v.note, setupX+setupW/2, 615, 17, text.AlignCenter, clr)
	list[setupBack].draw(c, 24, g.lit(setupBack, v.focus))
	list[setupStart].draw(c, 30, v.focus == setupStart || g.touch.active)

	for i, p := range g.presets() {
		b := list[setupList+i]
		back, main, sub := panelBack, white, muted
		if p == r {
			back, main, sub = gold, ink, ink
		}
		c.rect(b.x, b.y, b.w, b.h, back)
		mark, name := iconStar, rulesText(p)
		note := "Toplam " + minutes(p.Halves*p.Seconds)
		if i == 0 {
			mark, name, note = iconHome, "Varsayılan", rulesText(p)
		}
		c.icon(mark, b.x+32, b.y+b.h/2, 24, sub)
		c.fit(name, b.x+62, b.y+23, 21, b.w-74, text.AlignStart, main)
		c.text(note, b.x+62, b.y+48, 15, text.AlignStart, sub)
		if g.lit(setupList+i, v.focus) {
			c.frame(b.x+1.5, b.y+1.5, b.w-3, b.h-3, 3, white)
		}
	}
	if len(g.presets()) == 1 {
		c.text("Beğendiğin ayarı kaydet,\nsonraki maçlarda buradan seç.", setupLeft+setupWide/2, 220, 17, text.AlignCenter, muted)
	}
}

// drawMaybe o an işe yaramayan düğmeyi soluk çizer.
func (g *Game) drawMaybe(c canvas, b button, size float64, i int, works bool) {
	if !works {
		c.rect(b.x, b.y, b.w, b.h, touchBack)
		b.drawFace(c, size, touchEdge)
		if g.lit(i, g.setup.focus) {
			c.frame(b.x+1.5, b.y+1.5, b.w-3, b.h-3, 3, touchEdge)
		}
		return
	}
	b.draw(c, size, g.lit(i, g.setup.focus))
}
