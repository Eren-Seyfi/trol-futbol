package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
	"futbol/team"
)

// leagueView lig ekranının durumudur.
type leagueView struct {
	tab, focus int
	week       int // skorlarda gösterilen hafta
}

// Lig ekranının sekmeleri ve düğmeleri.
const (
	leagueTable = iota
	leagueScores
	leagueScorers
	leaguePlay // sıradaki maç; sezon bittiyse yeni sezon
	leagueBack
	leaguePrev // yalnızca skorlarda
	leagueNext
)

const (
	leagueX, leagueW   = 40.0, 820.0
	leagueTop          = 144.0
	leagueSide, sideW  = 880.0, 360.0 // sağdaki sıradaki maç
	leagueRowH, scoreH = 38.0, 70.0
)

var (
	formColor = map[int]color.NRGBA{3: {92, 200, 110, 255}, 1: {190, 190, 190, 255}, 0: {225, 92, 78, 255}}
	ownBack   = color.NRGBA{255, 209, 72, 60}
	stripe    = color.NRGBA{255, 255, 255, 14}
)

func newRand() *rand.Rand { return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) }

// openLeague puan tablosunu açar; lig yoksa kurar.
func (g *Game) openLeague() {
	if g.humans > 0 || g.league { // lig maçından dönülüyor
		g.openMenu()
	}
	if g.club.League == nil {
		g.club.OpenLeague(newRand())
		g.clubChanged()
	}
	g.screen = leagueScreen
	g.leagueView = leagueView{focus: leaguePlay, week: max(0, g.club.League.Week()-1)}
}

// rivalName maçın rakibidir: ligde fikstürden, yoksa senin seçiminden gelir.
func (g *Game) rivalName() string {
	if g.league {
		if r := g.club.League.Next(); r != nil {
			return r.Name
		}
	}
	return g.set.Rival
}

func (g *Game) leagueButtons() []button {
	const w = (leagueW - 2*9) / 3
	list := []button{
		{icon: iconTrophy, label: "Puan Tablosu"}, {icon: iconGrid, label: "Skorlar"}, {icon: iconCrown, label: "Gol Krallığı"},
		leaguePlay: {leagueSide, 544, sideW, 76, iconPlay, "Maça çık"},
		leagueBack: {leagueSide, 632, sideW, 64, iconHome, "Ana menü"},
		leaguePrev: {}, leagueNext: {},
	}
	for i := range leaguePlay {
		list[i].x, list[i].y, list[i].w, list[i].h = leagueX+float64(i)*(w+9), 74, w, 60
	}
	if g.club.League.Over() {
		list[leaguePlay].icon, list[leaguePlay].label = iconAgain, "Yeni sezon"
	}
	if g.leagueView.tab == leagueScores {
		list[leaguePrev] = button{leagueX, leagueTop, 150, 54, iconBack, ""}
		list[leagueNext] = button{leagueX + leagueW - 150, leagueTop, 150, 54, iconNext, ""}
	}
	return list
}

func (g *Game) updateLeague() {
	v, l := &g.leagueView, g.club.League
	hit := -1
	v.focus, hit = g.navigate(g.leagueButtons(), v.focus)
	if hit < 0 {
		if g.leaving() {
			g.openMenu()
		}
		return
	}
	g.sound.blipAccept()
	switch hit {
	case leaguePlay:
		if l.Over() {
			g.club.NextSeason(newRand())
			g.clubChanged()
			v.tab, v.week = leagueTable, 0
			return
		}
		g.league = true
		g.openSetup(false)
	case leagueBack:
		g.openMenu()
	case leaguePrev: // ilk haftadan sonuncuya, sonuncudan ilkine geçilir
		v.week = (v.week + team.LeagueWeeks - 1) % team.LeagueWeeks
	case leagueNext:
		v.week = (v.week + 1) % team.LeagueWeeks
	default:
		v.tab = hit
	}
}

// noteGoal az önce atılan golü maçın gol listesine yazar.
func (g *Game) noteGoal() {
	m := g.match
	goal := team.Goal{Away: m.LastScorer == sim.Away, Who: g.scorer}
	if !m.DogHasBall() && g.carrier < len(m.Players) && m.Players[g.carrier].Team != m.LastScorer {
		goal.Own = true
	}
	total := float64(m.Rules.Halves) * m.HalfLength
	goal.Minute = min(90, max(1, int(math.Ceil(m.Played()/total*90))))
	g.goals = append(g.goals, goal)
}

// closeWeek biten lig maçını tabloya yazar, sezon bittiyse ödülü döner.
func (g *Game) closeWeek() int {
	goals := slices.Clone(g.goals)
	for side, want := range g.match.Score { // liste skoru her koşulda tutsun
		away, have := side == int(sim.Away), 0
		goals = slices.DeleteFunc(goals, func(x team.Goal) bool {
			if x.Away != away {
				return false
			}
			have++
			return have > want
		})
		for ; have < want; have++ {
			goals = append(goals, team.Goal{Away: away, Minute: 90})
		}
	}
	return g.club.PlayWeek(goals, newRand())
}

// abandon yarıda bırakılan lig maçını hükmen yenilgi yazar. Süren bir lig maçı
// yoksa bir şey yapmaz ve false döner.
func (g *Game) abandon() bool {
	if !g.league || g.humans == 0 || g.match.Phase == sim.FullTime {
		return false
	}
	g.club.Forfeit(newRand())
	g.clubChanged()
	return true
}

// goalLines bir tarafın gollerini oyuncu oyuncu yazar: "Osimhen 12', 45'".
// Dörtten çok atanın dakikaları sığmaz, yalnızca sayısı yazılır.
func goalLines(goals []team.Goal, away bool) []string {
	var names, lines []string
	var counts []int
	for _, goal := range goals {
		if goal.Away != away {
			continue
		}
		name, minute := goal.Who, fmt.Sprintf("%d'", goal.Minute)
		switch {
		case goal.Own:
			name = "Kendi kalesine"
		case name == "":
			name = "Gol"
		}
		if i := slices.Index(names, name); i >= 0 {
			lines[i] += ", " + minute
			if counts[i]++; counts[i] > 4 {
				lines[i] = fmt.Sprintf("%s (%d gol)", name, counts[i])
			}
			continue
		}
		names, lines, counts = append(names, name), append(lines, name+" "+minute), append(counts, 1)
	}
	return lines
}

// drawGoals maç sonunda golcüleri skorun iki yanına yazar.
func (g *Game) drawGoals(c canvas) {
	const rows = 4
	for side, align := range []text.Align{text.AlignEnd, text.AlignStart} {
		lines := goalLines(g.goals, side == 1)
		if len(lines) > rows {
			lines = append(lines[:rows-1], fmt.Sprintf("ve %d golcü daha", len(lines)-rows+1))
		}
		x := designW/2 + float64(2*side-1)*104
		for i, s := range lines {
			c.fit(s, x, 345+(float64(i)-float64(len(lines)-1)/2)*20, 15, 164, align, white)
		}
	}
}

// face takımın adı ve resmidir; 0 sensin.
func (g *Game) face(i int) (string, *ebiten.Image) {
	r := g.club.League.Rival(i)
	if r == nil {
		return g.club.Name, g.logo
	}
	return r.Name, g.rivalView.picture(r)
}

func (g *Game) drawLeague(c canvas) {
	v, l := &g.leagueView, g.club.League
	g.title(c, "LİG")
	when := fmt.Sprintf("%d. sezon, %d. hafta", l.Season, l.Week()+1)
	if l.Over() {
		when = fmt.Sprintf("%d. sezon bitti", l.Season)
	}
	c.text(when, 130, 43, 22, text.AlignStart, gold)
	list := g.leagueButtons()
	for i := range leaguePlay {
		g.drawTab(c, list[i], 22, i == v.tab, i == v.focus)
	}
	switch v.tab {
	case leagueTable:
		g.drawTable(c, l)
	case leagueScores:
		g.drawScores(c, l, list)
	default:
		g.drawScorers(c, l)
	}
	g.drawNext(c, l)
	list[leaguePlay].draw(c, 30, v.focus == leaguePlay || g.touch.active)
	list[leagueBack].draw(c, 24, g.lit(leagueBack, v.focus))
}

func (g *Game) drawTable(c canvas, l *team.League) {
	c.rect(leagueX, leagueTop, leagueW, 27+leagueRowH*team.LeagueSize, panelBack)
	heads := []string{"O", "G", "B", "M", "AG", "YG", "AV", "P"}
	x := func(i int) float64 { return leagueX + 372 + float64(i)*44 }
	c.text("TAKIM", leagueX+92, leagueTop+14, 14, text.AlignStart, gold)
	for i, h := range heads {
		c.text(h, x(i), leagueTop+14, 14, text.AlignCenter, gold)
	}
	c.text("SON 5", leagueX+755, leagueTop+14, 14, text.AlignCenter, gold)
	for i, r := range l.Table() {
		top := leagueTop + 27 + float64(i)*leagueRowH
		y, clr := top+leagueRowH/2, white
		if r.Team == 0 {
			c.rect(leagueX, top, leagueW, leagueRowH, ownBack)
			clr = gold
		} else if i%2 == 0 {
			c.rect(leagueX, top, leagueW, leagueRowH, stripe)
		}
		name, pic := g.face(r.Team)
		c.text(itoa(i+1), leagueX+28, y, 18, text.AlignCenter, clr)
		c.emblem(pic, leagueX+50, top+4, leagueRowH-8)
		c.fit(name, leagueX+92, y, 19, 240, text.AlignStart, clr)
		diff := itoa(r.Diff())
		if r.Diff() > 0 {
			diff = "+" + diff
		}
		for k, s := range []string{itoa(r.Played()), itoa(r.Won), itoa(r.Drawn), itoa(r.Lost), itoa(r.For), itoa(r.Against), diff, itoa(r.Points())} {
			size := 17.0
			if k == len(heads)-1 {
				size = 21
			}
			c.text(s, x(k), y, size, text.AlignCenter, clr)
		}
		for k, p := range r.Form {
			c.circle(leagueX+755+(float64(k)-float64(len(r.Form)-1)/2)*19, y, 6.5, formColor[p])
		}
	}
}

func (g *Game) drawScores(c canvas, l *team.League, list []button) {
	v := g.leagueView
	const mid = leagueX + leagueW/2
	c.rect(leagueX, leagueTop, leagueW, 54, panelBack)
	note := "oynandı"
	if v.week == l.Week() {
		note = "sıradaki hafta"
	} else if v.week > l.Week() {
		note = "oynanmadı"
	}
	c.text(fmt.Sprintf("%d. HAFTA", v.week+1), mid, leagueTop+20, 24, text.AlignCenter, gold)
	c.text(note, mid, leagueTop+42, 14, text.AlignCenter, muted)
	for _, i := range []int{leaguePrev, leagueNext} {
		list[i].draw(c, 28, g.lit(i, v.focus))
	}
	for i, f := range l.Games(v.week) {
		top := leagueTop + 60 + float64(i)*(scoreH+1)
		c.rect(leagueX, top, leagueW, scoreH, panelBack)
		if i == 0 { // senin maçın
			c.rect(leagueX, top, leagueW, scoreH, ownBack)
		}
		y, score := top+24, "-"
		if v.week < l.Week() {
			a, b := f.Score()
			score = fmt.Sprintf("%d - %d", a, b)
		} else {
			y = top + scoreH/2
		}
		c.text(score, mid, y, 28, text.AlignCenter, gold)
		for side, t := range []int{f.Home, f.Away} {
			dir, align := float64(2*side-1), []text.Align{text.AlignEnd, text.AlignStart}[side]
			name, pic := g.face(t)
			clr := white
			if t == 0 {
				clr = gold
			}
			c.emblem(pic, mid+dir*78-17, y-17, 34)
			c.fit(name, mid+dir*106, y, 21, 290, align, clr)
			under := strings.Join(goalLines(f.Goals, side == 1), "   ")
			if f.Forfeit && under != "" {
				under = "Hükmen"
			}
			c.fit(under, mid+dir*62, top+54, 14, 315, align, muted)
		}
	}
}

func (g *Game) drawScorers(c canvas, l *team.League) {
	c.rect(leagueX, leagueTop, leagueW, 27+leagueRowH*team.LeagueSize, panelBack)
	c.text("OYUNCU", leagueX+92, leagueTop+14, 14, text.AlignStart, gold)
	c.text("TAKIM", leagueX+430, leagueTop+14, 14, text.AlignStart, gold)
	c.text("GOL", leagueX+755, leagueTop+14, 14, text.AlignCenter, gold)
	scorers := l.Scorers()
	if len(scorers) == 0 {
		c.text("Henüz gol yok: ilk haftayı oyna.", leagueX+leagueW/2, leagueTop+260, 20, text.AlignCenter, muted)
	}
	for i, s := range scorers[:min(len(scorers), team.LeagueSize)] {
		top := leagueTop + 27 + float64(i)*leagueRowH
		y, clr := top+leagueRowH/2, white
		if s.Team == 0 {
			c.rect(leagueX, top, leagueW, leagueRowH, ownBack)
			clr = gold
		} else if i%2 == 0 {
			c.rect(leagueX, top, leagueW, leagueRowH, stripe)
		}
		if i == 0 {
			c.icon(iconCrown, leagueX+66, y, 22, gold)
		}
		c.text(itoa(i+1), leagueX+28, y, 18, text.AlignCenter, clr)
		c.fit(s.Name, leagueX+92, y, 19, 320, text.AlignStart, clr)
		if s.Team >= 0 { // köpeğin takımı yok
			name, pic := g.face(s.Team)
			c.emblem(pic, leagueX+430, top+4, leagueRowH-8)
			c.fit(name, leagueX+472, y, 18, 230, text.AlignStart, clr)
		}
		c.text(itoa(s.Goals), leagueX+755, y, 22, text.AlignCenter, clr)
	}
}

// drawNext sağdaki sıradaki maçı, sezon bittiyse sonucu çizer.
func (g *Game) drawNext(c canvas, l *team.League) {
	const mid = leagueSide + sideW/2
	c.rect(leagueSide, 74, sideW, 456, panelBack)
	if l.Titles > 0 {
		c.icon(iconTrophy, mid-62, 506, 20, gold)
		c.text(fmt.Sprintf("%d şampiyonluk", l.Titles), mid-44, 506, 17, text.AlignStart, gold)
	}
	place := l.Place(0)
	if l.Over() {
		head := fmt.Sprintf("Ligi %d. sırada bitirdin", place)
		mark := iconFlag
		if place == 1 {
			head, mark = "ŞAMPİYONSUN!", iconTrophy
		}
		c.icon(mark, mid, 190, 120, gold)
		c.fit(head, mid, 310, 30, sideW-30, text.AlignCenter, white)
		c.icon(iconCoins, mid-44, 360, 24, gold)
		c.text("+"+itoa(l.Prize), mid-24, 361, 24, text.AlignStart, gold)
		if best := l.Scorers(); len(best) > 0 {
			c.text("Gol kralı", mid, 418, 15, text.AlignCenter, muted)
			c.fit(fmt.Sprintf("%s (%d gol)", best[0].Name, best[0].Goals), mid, 444, 20, sideW-30, text.AlignCenter, white)
		}
		return
	}
	f := l.Games(l.Week())[0]
	c.text("SIRADAKİ MAÇIN", mid, 104, 20, text.AlignCenter, gold)
	for side, t := range []int{f.Home, f.Away} {
		y := 136 + float64(side)*186
		name, pic := g.face(t)
		c.emblem(pic, mid-50, y, 100)
		c.fit(name, mid, y+120, 24, sideW-30, text.AlignCenter, white)
		where := "Ev sahibi"
		if side == 1 {
			where = "Deplasman"
		}
		if l.Week() > 0 {
			where = fmt.Sprintf("%s, %d. sırada", where, l.Place(t))
		}
		c.text(where, mid, y+146, 15, text.AlignCenter, muted)
	}
}
