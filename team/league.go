package team

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"futbol/sim"
)

const (
	LeagueSize  = 14             // sen, gerçek kulüpler ve boşluğu dolduran bir kurmaca takım
	LeagueWeeks = LeagueSize - 1 // herkes herkesle bir kez oynar
	formLength  = 5

	// DogName trol modunda topu kapıp gol atan köpeğin golcü listesindeki adıdır.
	DogName = "KÖPEK"
)

// prizes sezon sonunda ilk dört takımın aldığı paradır; gerisi sonuncusunu alır.
var prizes = [...]int{1000, 600, 400, 250, 100}

// Goal atılmış bir goldür.
type Goal struct {
	Away   bool   `json:",omitempty"` // deplasman takımının hanesine yazıldı
	Who    string `json:",omitempty"` // adı bilinmiyorsa boş
	Own    bool   `json:",omitempty"` // kendi kalesine
	Minute int    // 90 dakikalık maça göre
}

// Fixture haftanın bir maçıdır. Takımlar League.Teams sırasıyla yazılır.
type Fixture struct {
	Home, Away int
	Goals      []Goal `json:",omitempty"`
	Forfeit    bool   `json:",omitempty"` // maçtan çıktın, hükmen yenildin
}

// Score maçın skorudur.
func (f Fixture) Score() (home, away int) {
	for _, g := range f.Goals {
		if g.Away {
			away++
		} else {
			home++
		}
	}
	return home, away
}

// League süren sezondur. Yalnızca oynanan maçlar saklanır: puan tablosu ve gol
// krallığı onlardan hesaplanır, birbirlerini tutmamaları mümkün değildir.
type League struct {
	Season  int
	Teams   []string // ilki sensin ve boştur, adın değişebilir
	Results [][]Fixture
	Titles  int // kazanılan şampiyonluklar
	Prize   int // biten sezonun ödülü
}

// newSeason sıradaki sezonu kurar; old nil olabilir.
func newSeason(old *League, rng *rand.Rand) *League {
	l := &League{Season: 1, Teams: []string{""}}
	if old != nil {
		l.Season, l.Titles = old.Season+1, old.Titles
	}
	var spare []string
	for _, r := range Rivals {
		switch r.Kind {
		case Clubs:
			l.Teams = append(l.Teams, r.Name)
		case Invented:
			spare = append(spare, r.Name)
		}
	}
	rng.Shuffle(len(spare), func(i, j int) { spare[i], spare[j] = spare[j], spare[i] })
	l.Teams = append(l.Teams, spare[:LeagueSize-len(l.Teams)]...)
	others := l.Teams[1:]
	rng.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
	return l
}

// OpenLeague ligi verir; yoksa ilk sezonu başlatır.
func (c *Club) OpenLeague(rng *rand.Rand) *League {
	if c.League == nil {
		c.League = newSeason(nil, rng)
	}
	return c.League
}

// NextSeason biten sezonun ardından yenisini başlatır.
func (c *Club) NextSeason(rng *rand.Rand) {
	if c.League.Over() {
		c.League = newSeason(c.League, rng)
	}
}

// valid kaydın bu sürümün takımlarıyla ve fikstürüyle uyuştuğunu söyler.
func (l *League) valid() bool {
	if len(l.Teams) != LeagueSize || l.Teams[0] != "" || len(l.Results) > LeagueWeeks {
		return false
	}
	for i, name := range l.Teams[1:] {
		if _, ok := FindRival(name); !ok || slices.Contains(l.Teams[:i+1], name) {
			return false
		}
	}
	for week, list := range l.Results {
		if !slices.EqualFunc(list, l.pairs(week), func(a, b Fixture) bool { return a.Home == b.Home && a.Away == b.Away }) {
			return false
		}
	}
	return true
}

// Week sıradaki haftadır, 0'dan başlar.
func (l *League) Week() int { return len(l.Results) }

// Over sezonun bittiğini söyler.
func (l *League) Over() bool { return l.Week() >= LeagueWeeks }

// Rival takımın rakip listesindeki halidir; senin takımın için nil.
func (l *League) Rival(i int) *Rival {
	r, _ := FindRival(l.Teams[i])
	return r
}

// pairs haftanın eşleşmeleridir (daire yöntemi): ilk takım yerinde durur,
// ötekiler her hafta bir yer kayar, karşı karşıya gelenler oynar.
func (l *League) pairs(week int) []Fixture {
	at := func(i int) int {
		if i == 0 {
			return 0
		}
		return 1 + (i-1+week)%(LeagueSize-1)
	}
	list := make([]Fixture, LeagueSize/2)
	for i := range list {
		f := Fixture{Home: at(i), Away: at(LeagueSize - 1 - i)}
		if i == 0 && week%2 == 1 || i%2 == 1 { // iç saha ve deplasman dengelensin
			f.Home, f.Away = f.Away, f.Home
		}
		list[i] = f
	}
	return list
}

// Games haftanın maçlarıdır; henüz oynanmadıysa golleri boştur.
func (l *League) Games(week int) []Fixture {
	if week < l.Week() {
		return l.Results[week]
	}
	return l.pairs(week)
}

// Next sıradaki rakibindir; sezon bittiyse nil.
func (l *League) Next() *Rival {
	if l.Over() {
		return nil
	}
	f := l.pairs(l.Week())[0]
	return l.Rival(f.Home + f.Away) // biri sensin: 0
}

// PlayWeek haftayı kapatır: goals senin maçının golleridir (Away rakibin
// attığı), ötekiler güçlere göre oynatılır. Sezon bittiyse ödülü döner.
func (c *Club) PlayWeek(goals []Goal, rng *rand.Rand) (prize int) {
	l := c.League
	if l == nil || l.Over() {
		return 0
	}
	list := l.pairs(l.Week())
	for i := range list {
		f := &list[i]
		if i > 0 {
			f.Goals = simulate(l.Rival(f.Home), l.Rival(f.Away), rng)
			continue
		}
		f.Goals = slices.Clone(goals)
		if f.Away == 0 { // deplasmandasın
			for k := range f.Goals {
				f.Goals[k].Away = !f.Goals[k].Away
			}
		}
	}
	l.Results = append(l.Results, list)
	if !l.Over() {
		return 0
	}
	place := l.Place(0)
	if place == 1 {
		l.Titles++
	}
	l.Prize = prizes[min(place, len(prizes))-1]
	c.Coins += l.Prize
	return l.Prize
}

// forfeitGoals hükmen yenilgide rakibe yazılan gol sayısıdır.
const forfeitGoals = 3

// Forfeit yarıda bırakılan lig maçını hükmen yenilgi sayıp haftayı kapatır.
// Maç para getirmez, taraftar götürür; sezon bittiyse ödülü yine verilir.
func (c *Club) Forfeit(rng *rand.Rand) {
	l := c.League
	if l == nil || l.Over() {
		return
	}
	c.Finish(Result{Against: forfeitGoals})
	c.PlayWeek(slices.Repeat([]Goal{{Away: true, Minute: 90}}, forfeitGoals), rng)
	l.Results[l.Week()-1][0].Forfeit = true
}

// simulate iki rakibin maçını oynatır.
func simulate(home, away *Rival, rng *rand.Rand) []Goal {
	var goals []Goal
	gap := float64(home.Strength() - away.Strength())
	for i, r := range []*Rival{home, away} {
		mean := 1.5 * math.Exp(gap/16) // ev sahibi biraz daha çok atar
		if i == 1 {
			mean = 1.2 * math.Exp(-gap/16)
		}
		for range poisson(mean, rng) {
			goals = append(goals, Goal{Away: i == 1, Who: r.scorer(rng), Minute: 1 + rng.IntN(90)})
		}
	}
	slices.SortStableFunc(goals, func(a, b Goal) int { return a.Minute - b.Minute })
	return goals
}

// poisson ortalaması mean olan rastgele bir gol sayısıdır.
func poisson(mean float64, rng *rand.Rand) int {
	n, limit := 0, math.Exp(-mean)
	for p := rng.Float64(); p > limit && n < 9; p *= rng.Float64() {
		n++
	}
	return n
}

// scorer golü atan oyuncuyu seçer: forvetler daha çok, yedekler daha az atar.
// Kurmaca takımın oyuncularının adı yoktur.
func (r *Rival) scorer(rng *rand.Rand) string {
	if !r.Real() {
		return ""
	}
	var weight [sim.MaxTeam]int
	sum := 0
	for i, c := range r.Cards {
		weight[i] = []int{Keeper: 0, Defender: 2, Midfielder: 5, Forward: 12}[c.Role]
		if i >= sim.TeamSize {
			weight[i] /= 2
		}
		sum += weight[i]
	}
	at := rng.IntN(sum)
	for i, w := range weight {
		if at -= w; at < 0 {
			return r.Cards[i].Name
		}
	}
	return ""
}

// Row puan tablosunun bir satırıdır.
type Row struct {
	Team             int
	Won, Drawn, Lost int
	For, Against     int
	Form             []int // son maçlarda alınan puanlar, en yenisi sonda
}

func (r Row) Played() int { return r.Won + r.Drawn + r.Lost }
func (r Row) Points() int { return 3*r.Won + r.Drawn }
func (r Row) Diff() int   { return r.For - r.Against }

func (r *Row) add(scored, conceded int) {
	r.For, r.Against = r.For+scored, r.Against+conceded
	points := 0
	switch {
	case scored > conceded:
		r.Won++
		points = 3
	case scored == conceded:
		r.Drawn++
		points = 1
	default:
		r.Lost++
	}
	if r.Form = append(r.Form, points); len(r.Form) > formLength {
		r.Form = r.Form[1:]
	}
}

// Table puan tablosudur: önce puana, sonra averaja, sonra atılan gole bakılır.
func (l *League) Table() []Row {
	rows := make([]Row, len(l.Teams))
	for i := range rows {
		rows[i].Team = i
	}
	for _, week := range l.Results {
		for _, f := range week {
			home, away := f.Score()
			rows[f.Home].add(home, away)
			rows[f.Away].add(away, home)
		}
	}
	slices.SortStableFunc(rows, func(a, b Row) int {
		return cmp.Or(b.Points()-a.Points(), b.Diff()-a.Diff(), b.For-a.For, strings.Compare(l.Teams[a.Team], l.Teams[b.Team]))
	})
	return rows
}

// Place takımın tablodaki sırasıdır, 1'den başlar.
func (l *League) Place(team int) int {
	return 1 + slices.IndexFunc(l.Table(), func(r Row) bool { return r.Team == team })
}

// Scorer gol krallığının bir satırıdır. Köpeğin takımı yoktur: -1.
type Scorer struct {
	Name  string
	Team  int
	Goals int
}

// Scorers gol krallığıdır; adsız ve kendi kalesine atılan goller sayılmaz.
func (l *League) Scorers() []Scorer {
	var list []Scorer
	for _, week := range l.Results {
		for _, f := range week {
			for _, g := range f.Goals {
				if g.Who == "" || g.Own {
					continue
				}
				s := Scorer{Name: g.Who, Team: f.Home}
				if g.Away {
					s.Team = f.Away
				}
				if g.Who == DogName {
					s.Team = -1
				}
				i := slices.IndexFunc(list, func(o Scorer) bool { return o.Name == s.Name && o.Team == s.Team })
				if i < 0 {
					i, list = len(list), append(list, s)
				}
				list[i].Goals++
			}
		}
	}
	slices.SortStableFunc(list, func(a, b Scorer) int { return cmp.Or(b.Goals-a.Goals, strings.Compare(a.Name, b.Name)) })
	return list
}
