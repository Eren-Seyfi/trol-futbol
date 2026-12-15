package team

import (
	"slices"

	"futbol/sim"
)

// RivalKind rakip takımın türüdür.
type RivalKind int

const (
	Clubs RivalKind = iota
	Nations
	Invented
	KindCount = iota
)

var KindNames = [KindCount]string{"Kulüpler", "Milli takımlar", "Kurmaca"}

// Rival maç yapılabilecek bir takımdır. Gerçek takımlarda yalnızca adlar ve
// renkler gerçektir: güçler tahminidir, arma yerine renklerden çizilen bir
// amblem kullanılır.
type Rival struct {
	Name  string // ayar dosyası takımı bununla hatırlar
	Kind  RivalKind
	Kit   Kit
	Cards [sim.MaxTeam]Card // kurmaca takımlarda boştur
	Logo  Art
	Flag  Art
}

// Real takımın gerçek oyuncuları olduğunu söyler.
func (r *Rival) Real() bool { return r.Cards[0].Name != "" }

// Strength ilk beşin ortalama gücüdür.
func (r *Rival) Strength() int {
	if !r.Real() {
		return sim.Neutral
	}
	sum := 0
	for _, c := range r.Cards[:sim.TeamSize] {
		sum += c.Overall()
	}
	return (sum + sim.TeamSize/2) / sim.TeamSize
}

// Lineup takımın maç motoruna verilecek halidir. Zorluğu asıl belirleyen
// seviyedir: 80-90'lık kadrolar olduğu gibi oynasa "Kolay" bile kazanılmazdı.
// Bu yüzden güçler nötrün çevresine çekilir ve özel yeteneği yalnızca takımın
// yıldızı kullanır. Böylece güçlü takım zayıftan zordur ama maç oynanır kalır.
func (r *Rival) Lineup() sim.Lineup {
	l := sim.NeutralLineup()
	if !r.Real() {
		return l
	}
	for i, c := range r.Cards {
		s := &l.Sheets[i].Ratings
		*s = c.Ratings
		for _, v := range []*int{&s.Pace, &s.Shot, &s.Pass, &s.Defence, &s.Stamina, &s.Keeping} {
			*v = sim.Neutral - 1 + (*v-81)*4/5
		}
	}
	star := r.Star()
	l.Sheets[star].Trait = r.Cards[star].Trait
	return l
}

// Star ilk beşin en güçlüsünün sırasıdır.
func (r *Rival) Star() int {
	best := 0
	for i, c := range r.Cards[:sim.TeamSize] {
		if c.Overall() > r.Cards[best].Overall() {
			best = i
		}
	}
	return best
}

// FindRival takımı adıyla bulur.
func FindRival(name string) (*Rival, bool) {
	i := slices.IndexFunc(Rivals, func(r *Rival) bool { return r.Name == name })
	if i < 0 {
		return nil, false
	}
	return Rivals[i], true
}

// star gerçek bir oyuncunun elle yazılan kısmıdır. Sonraki üç sayı çizimdeki
// yaklaşık görünüştür: ten, saç rengi, saç biçimi.
type star struct {
	name            string
	role            Role
	overall         int
	trait           sim.Trait
	skin, hair, cut int
}

const (
	gk = Keeper
	df = Defender
	mf = Midfielder
	fw = Forward
)

// squads gerçek takımların kadrolarıdır: ilk beş (kaleciden
// forvete) ve iki yedek. Kulüpler Eylül 2026, milli takımlar 2026 Dünya
// Kupası kadrosundandır.
var squads = []struct {
	name  string
	kind  RivalKind
	kit   Kit
	logo  int // Templates içindeki sıra; milli takımlarda bayrak kullanılır
	stars [sim.MaxTeam]star
}{
	{"GALATASARAY", Clubs, Kit{2, 5, 8, Halves}, 2, [...]star{
		{"Uğurcan Çakır", gk, 84, sim.Cat, 1, 1, 0}, {"Davinson Sánchez", df, 84, sim.Wall, 4, 0, 0}, {"Lucas Torreira", mf, 83, sim.Engine, 1, 0, 0},
		{"Leroy Sané", fw, 84, sim.Wind, 3, 0, 3}, {"Victor Osimhen", fw, 88, sim.Rocket, 4, 3, 0},
		{"Barış Alper Yılmaz", fw, 82, sim.Engine, 1, 0, 1}, {"Rafael Leão", fw, 85, sim.Dribbler, 4, 0, 3}}},
	{"FENERBAHÇE", Clubs, Kit{11, 5, 4, Stripes}, 1, [...]star{
		{"Ederson", gk, 86, sim.Maestro, 1, 1, 0}, {"Milan Škriniar", df, 83, sim.Wall, 0, 1, 0}, {"N'Golo Kanté", mf, 83, sim.Engine, 4, 0, 4},
		{"Marco Asensio", mf, 84, sim.Rocket, 1, 1, 0}, {"Mason Greenwood", fw, 84, sim.Rocket, 2, 0, 0},
		{"Mattéo Guendouzi", mf, 81, sim.Engine, 1, 2, 3}, {"Kerem Aktürkoğlu", fw, 81, sim.Wind, 1, 1, 0}}},
	{"BEŞİKTAŞ", Clubs, Kit{16, 1, 5, Stripes}, 1, [...]star{
		{"Alexander Nübel", gk, 81, sim.NoTrait, 0, 3, 0}, {"Emmanuel Agbadou", df, 80, sim.Wall, 4, 0, 0}, {"Orkun Kökçü", mf, 83, sim.Maestro, 1, 0, 0},
		{"Leandro Trossard", mf, 83, sim.Cool, 0, 2, 0}, {"Dušan Vlahović", fw, 84, sim.Rocket, 0, 2, 0},
		{"Wilfred Ndidi", mf, 80, sim.Wall, 4, 0, 0}, {"Václav Černý", mf, 79, sim.Dribbler, 0, 3, 0}}},
	{"TRABZONSPOR", Clubs, Kit{3, 9, 5, Stripes}, 0, [...]star{
		{"André Onana", gk, 81, sim.Cat, 4, 0, 0}, {"Stefan Savić", df, 80, sim.Wall, 0, 1, 0}, {"Fabinho", mf, 80, sim.Wall, 3, 0, 0},
		{"Mohamed Salah", fw, 87, sim.Wind, 2, 0, 3}, {"Paul Onuachu", fw, 81, sim.Rocket, 4, 0, 0},
		{"Ernest Muçi", mf, 79, sim.Cool, 0, 1, 0}, {"Ruslan Malinovskyi", mf, 78, sim.Rocket, 0, 3, 0}}},
	{"REAL MADRID", Clubs, Kit{1, 5, 8, Plain}, 3, [...]star{
		{"Thibaut Courtois", gk, 90, sim.Cat, 0, 1, 0}, {"Éder Militão", df, 86, sim.Wind, 3, 0, 0}, {"Jude Bellingham", mf, 90, sim.Engine, 3, 0, 0},
		{"Vinícius Júnior", fw, 90, sim.Dribbler, 4, 0, 0}, {"Kylian Mbappé", fw, 92, sim.Wind, 3, 0, 0},
		{"Federico Valverde", mf, 89, sim.Engine, 0, 2, 0}, {"Arda Güler", mf, 86, sim.Maestro, 0, 1, 0}}},
	{"BARCELONA", Clubs, Kit{10, 3, 5, Stripes}, 1, [...]star{
		{"Joan García", gk, 88, sim.Cat, 1, 1, 0}, {"Pau Cubarsí", df, 86, sim.Maestro, 0, 2, 0}, {"Pedri", mf, 90, sim.Maestro, 1, 0, 0},
		{"Raphinha", fw, 89, sim.Engine, 2, 0, 0}, {"Lamine Yamal", fw, 91, sim.Dribbler, 3, 3, 3},
		{"Rodri", mf, 88, sim.Wall, 1, 1, 0}, {"Frenkie de Jong", mf, 87, sim.Dribbler, 0, 3, 0}}},
	{"MAN. CITY", Clubs, Kit{9, 1, 4, Plain}, 3, [...]star{
		{"Donnarumma", gk, 90, sim.Cat, 0, 1, 0}, {"Rúben Dias", df, 88, sim.Wall, 1, 0, 0}, {"Phil Foden", mf, 87, sim.Dribbler, 0, 2, 0},
		{"Jérémy Doku", fw, 86, sim.Dribbler, 4, 0, 0}, {"Erling Haaland", fw, 92, sim.Rocket, 0, 3, 2},
		{"Joško Gvardiol", df, 86, sim.Engine, 0, 1, 0}, {"Rayan Cherki", mf, 86, sim.Maestro, 2, 0, 0}}},
	{"LIVERPOOL", Clubs, Kit{2, 5, 8, Plain}, 0, [...]star{
		{"Alisson", gk, 89, sim.Cat, 1, 1, 0}, {"Virgil van Dijk", df, 88, sim.Wall, 3, 0, 2}, {"Florian Wirtz", mf, 88, sim.Dribbler, 0, 2, 0},
		{"Szoboszlai", mf, 87, sim.Rocket, 0, 1, 0}, {"Alexander Isak", fw, 88, sim.Cool, 4, 0, 0},
		{"Ryan Gravenberch", mf, 86, sim.Engine, 4, 0, 0}, {"Hugo Ekitike", fw, 86, sim.Dribbler, 4, 0, 3}}},
	{"ARSENAL", Clubs, Kit{2, 1, 5, Sash}, 2, [...]star{
		{"David Raya", gk, 88, sim.Maestro, 1, 0, 0}, {"William Saliba", df, 88, sim.Wall, 4, 0, 0}, {"Declan Rice", mf, 89, sim.Engine, 0, 2, 0},
		{"Martin Ødegaard", mf, 88, sim.Maestro, 0, 3, 0}, {"Bukayo Saka", fw, 88, sim.Dribbler, 4, 0, 0},
		{"Gabriel", df, 88, sim.Wall, 3, 0, 0}, {"Viktor Gyökeres", fw, 86, sim.Rocket, 0, 3, 0}}},
	{"BAYERN MÜNİH", Clubs, Kit{2, 11, 7, Plain}, 3, [...]star{
		{"Manuel Neuer", gk, 86, sim.Cat, 0, 3, 0}, {"Upamecano", df, 87, sim.Wall, 4, 0, 0}, {"Joshua Kimmich", mf, 89, sim.Maestro, 0, 2, 0},
		{"Michael Olise", fw, 89, sim.Dribbler, 3, 0, 3}, {"Harry Kane", fw, 91, sim.Cool, 0, 2, 0},
		{"Jamal Musiala", mf, 88, sim.Dribbler, 3, 0, 0}, {"Luis Díaz", fw, 87, sim.Wind, 3, 0, 1}}},
	{"PARIS SG", Clubs, Kit{11, 2, 5, Sash}, 0, [...]star{
		{"Matvey Safonov", gk, 85, sim.NoTrait, 0, 2, 0}, {"Achraf Hakimi", df, 90, sim.Wind, 2, 0, 0}, {"Vitinha", mf, 90, sim.Maestro, 1, 0, 0},
		{"Kvaratskhelia", fw, 89, sim.Dribbler, 0, 1, 2}, {"Ousmane Dembélé", fw, 91, sim.Cool, 4, 0, 0},
		{"João Neves", mf, 88, sim.Engine, 1, 1, 0}, {"Nuno Mendes", df, 88, sim.Wind, 4, 0, 0}}},
	{"INTER", Clubs, Kit{10, 16, 4, Stripes}, 3, [...]star{
		{"Josep Martínez", gk, 82, sim.NoTrait, 1, 1, 0}, {"Alessandro Bastoni", df, 87, sim.Maestro, 0, 2, 0}, {"Nicolò Barella", mf, 87, sim.Engine, 0, 2, 0},
		{"Marcus Thuram", fw, 86, sim.Wind, 4, 0, 0}, {"Lautaro Martínez", fw, 88, sim.Cool, 1, 0, 0},
		{"Hakan Çalhanoğlu", mf, 86, sim.Rocket, 1, 1, 0}, {"Federico Dimarco", df, 86, sim.Rocket, 0, 2, 0}}},

	{"TÜRKİYE", Nations, Kit{2, 1, 8, Plain}, 0, [...]star{
		{"Uğurcan Çakır", gk, 84, sim.Cat, 1, 1, 0}, {"Merih Demiral", df, 82, sim.Wall, 1, 0, 0}, {"Hakan Çalhanoğlu", mf, 86, sim.Rocket, 1, 1, 0},
		{"Arda Güler", fw, 86, sim.Maestro, 0, 1, 0}, {"Kenan Yıldız", fw, 86, sim.Dribbler, 0, 1, 3},
		{"Orkun Kökçü", mf, 83, sim.Maestro, 1, 0, 0}, {"Ferdi Kadıoğlu", df, 83, sim.Engine, 1, 1, 0}}},
	{"ARJANTİN", Nations, Kit{9, 1, 5, Stripes}, 0, [...]star{
		{"Emiliano Martínez", gk, 88, sim.Cat, 1, 1, 0}, {"Cristian Romero", df, 87, sim.Wall, 1, 0, 0}, {"Enzo Fernández", mf, 87, sim.Maestro, 1, 1, 0},
		{"Lionel Messi", fw, 89, sim.Dribbler, 0, 2, 0}, {"Julián Álvarez", fw, 89, sim.Cool, 1, 1, 0},
		{"Mac Allister", mf, 86, sim.Engine, 0, 4, 0}, {"Lautaro Martínez", fw, 88, sim.Cool, 1, 0, 0}}},
	{"BREZİLYA", Nations, Kit{5, 7, 9, Plain}, 0, [...]star{
		{"Alisson", gk, 89, sim.Cat, 1, 1, 0}, {"Marquinhos", df, 87, sim.Wall, 2, 0, 0}, {"Bruno Guimarães", mf, 87, sim.Maestro, 2, 0, 0},
		{"Vinícius Júnior", fw, 90, sim.Dribbler, 4, 0, 0}, {"Raphinha", fw, 89, sim.Engine, 2, 0, 0},
		{"Casemiro", mf, 83, sim.Wall, 2, 0, 0}, {"Neymar", fw, 84, sim.Dribbler, 2, 1, 1}}},
	{"FRANSA", Nations, Kit{10, 1, 5, Plain}, 0, [...]star{
		{"Mike Maignan", gk, 88, sim.Cat, 4, 0, 0}, {"William Saliba", df, 88, sim.Wall, 4, 0, 0}, {"Michael Olise", mf, 89, sim.Dribbler, 3, 0, 3},
		{"Ousmane Dembélé", fw, 91, sim.Cool, 4, 0, 0}, {"Kylian Mbappé", fw, 92, sim.Wind, 3, 0, 0},
		{"Tchouaméni", mf, 86, sim.Wall, 4, 0, 0}, {"Désiré Doué", fw, 87, sim.Dribbler, 4, 0, 0}}},
	{"İSPANYA", Nations, Kit{2, 5, 7, Plain}, 0, [...]star{
		{"Unai Simón", gk, 87, sim.Cat, 0, 1, 0}, {"Pau Cubarsí", df, 86, sim.Maestro, 0, 2, 0}, {"Pedri", mf, 90, sim.Maestro, 1, 0, 0},
		{"Nico Williams", fw, 87, sim.Wind, 4, 3, 0}, {"Lamine Yamal", fw, 91, sim.Dribbler, 3, 3, 3},
		{"Rodri", mf, 88, sim.Wall, 1, 1, 0}, {"Mikel Oyarzabal", fw, 85, sim.Cool, 0, 1, 0}}},
	{"İNGİLTERE", Nations, Kit{1, 11, 7, Plain}, 0, [...]star{
		{"Jordan Pickford", gk, 86, sim.Rocket, 0, 3, 0}, {"Marc Guéhi", df, 86, sim.Wall, 4, 0, 0}, {"Declan Rice", mf, 89, sim.Engine, 0, 2, 0},
		{"Jude Bellingham", mf, 90, sim.Engine, 3, 0, 0}, {"Harry Kane", fw, 91, sim.Cool, 0, 2, 0},
		{"Bukayo Saka", fw, 88, sim.Dribbler, 4, 0, 0}, {"Elliot Anderson", mf, 85, sim.Engine, 0, 3, 0}}},
	{"PORTEKİZ", Nations, Kit{3, 7, 5, Plain}, 0, [...]star{
		{"Diogo Costa", gk, 87, sim.Cat, 1, 1, 0}, {"Rúben Dias", df, 88, sim.Wall, 1, 0, 0}, {"Vitinha", mf, 90, sim.Maestro, 1, 0, 0},
		{"Bruno Fernandes", mf, 88, sim.Rocket, 1, 1, 0}, {"Cristiano Ronaldo", fw, 85, sim.Rocket, 1, 1, 0},
		{"Nuno Mendes", df, 88, sim.Wind, 4, 0, 0}, {"Rafael Leão", fw, 85, sim.Dribbler, 4, 0, 3}}},
	{"ALMANYA", Nations, Kit{1, 16, 9, Sash}, 0, [...]star{
		{"Manuel Neuer", gk, 86, sim.Cat, 0, 3, 0}, {"Jonathan Tah", df, 86, sim.Wall, 4, 0, 0}, {"Joshua Kimmich", mf, 89, sim.Maestro, 0, 2, 0},
		{"Florian Wirtz", mf, 88, sim.Dribbler, 0, 2, 0}, {"Kai Havertz", fw, 85, sim.Cool, 0, 1, 0},
		{"Jamal Musiala", mf, 88, sim.Dribbler, 3, 0, 0}, {"Nick Woltemade", fw, 83, sim.NoTrait, 0, 2, 0}}},
	{"HOLLANDA", Nations, Kit{4, 11, 8, Plain}, 0, [...]star{
		{"Bart Verbruggen", gk, 85, sim.Cat, 0, 3, 0}, {"Virgil van Dijk", df, 88, sim.Wall, 3, 0, 2}, {"Frenkie de Jong", mf, 87, sim.Dribbler, 0, 3, 0},
		{"Tijjani Reijnders", mf, 86, sim.Maestro, 2, 0, 0}, {"Cody Gakpo", fw, 85, sim.Rocket, 3, 0, 0},
		{"Ryan Gravenberch", mf, 86, sim.Engine, 4, 0, 0}, {"Memphis Depay", fw, 81, sim.Cool, 3, 0, 0}}},
	{"FAS", Nations, Kit{2, 7, 5, Plain}, 0, [...]star{
		{"Yassine Bounou", gk, 86, sim.Cat, 1, 0, 0}, {"Achraf Hakimi", df, 90, sim.Wind, 2, 0, 0}, {"Azzedine Ounahi", mf, 81, sim.Dribbler, 2, 0, 3},
		{"Brahim Díaz", mf, 84, sim.Dribbler, 1, 0, 0}, {"Ayoub El Kaabi", fw, 81, sim.Cool, 2, 0, 0},
		{"Sofyan Amrabat", mf, 80, sim.Wall, 2, 0, 4}, {"Ayyoub Bouaddi", mf, 81, sim.Maestro, 2, 0, 3}}},
	{"JAPONYA", Nations, Kit{10, 1, 5, Plain}, 0, [...]star{
		{"Zion Suzuki", gk, 81, sim.Cat, 3, 0, 0}, {"Ko Itakura", df, 81, sim.Wall, 0, 0, 0}, {"Daichi Kamada", mf, 81, sim.Maestro, 0, 0, 0},
		{"Takefusa Kubo", fw, 83, sim.Dribbler, 0, 0, 0}, {"Ayase Ueda", fw, 81, sim.Rocket, 0, 0, 0},
		{"Wataru Endo", mf, 80, sim.Wall, 0, 0, 0}, {"Ritsu Doan", mf, 82, sim.Rocket, 0, 3, 0}}},
	{"SENEGAL", Nations, Kit{1, 7, 4, Plain}, 0, [...]star{
		{"Édouard Mendy", gk, 83, sim.Cat, 4, 0, 0}, {"Koulibaly", df, 83, sim.Wall, 4, 0, 4}, {"Pape Matar Sarr", mf, 82, sim.Engine, 4, 0, 0},
		{"Sadio Mané", fw, 84, sim.Wind, 4, 0, 0}, {"Nicolas Jackson", fw, 82, sim.Wind, 4, 0, 0},
		{"Iliman Ndiaye", fw, 83, sim.Dribbler, 4, 0, 0}, {"Lamine Camara", mf, 80, sim.Engine, 4, 0, 0}}},
}

// invented kurmaca takımlardır; oyuncularının gücü yalnızca zorluktan gelir.
var invented = []struct {
	name string
	kit  Kit
}{
	{"MAVİKENT", Kit{10, 1, 8, Plain}},
	{"DEMİRYOLU", Kit{16, 5, 8, Stripes}},
	{"MORTEPE", Kit{12, 1, 5, Sash}},
	{"ALEVSPOR", Kit{2, 16, 8, Halves}},
	{"SARIYAKA", Kit{5, 11, 13, Hoops}},
	{"KARLIDAĞ", Kit{1, 9, 4, Plain}},
	{"TURUNÇ SK", Kit{4, 1, 8, Plain}},
	{"LACİVERT FK", Kit{11, 4, 5, Hoops}},
}

// Rivals bütün rakiplerdir: önce kulüpler, sonra milli takımlar ve kurmacalar.
var Rivals = func() (list []*Rival) {
	seed := uint64(0)
	for _, s := range squads {
		r := &Rival{Name: s.name, Kind: s.kind, Kit: s.kit}
		for i, p := range s.stars {
			seed++
			c := newCard(row{p.name, p.role, p.overall, p.trait}, seed, 11)
			c.Skin, c.Hair, c.Cut = p.skin, p.hair, p.cut
			r.Cards[i] = c
		}
		if flag := flags[s.name]; s.kind == Nations {
			r.Flag, r.Logo = paint(FlagArt, flag), shieldArt(flag, s.kit.Trim)
		} else {
			r.Flag, r.Logo = Templates(FlagArt, s.kit)[s.logo], Templates(LogoArt, s.kit)[s.logo]
		}
		list = append(list, r)
	}
	for i, t := range invented {
		list = append(list, &Rival{Name: t.name, Kind: Invented, Kit: t.kit,
			Logo: Templates(LogoArt, t.kit)[i%4], Flag: Templates(FlagArt, t.kit)[i%5]})
	}
	return list
}()

// flags milli takımların bayraklarının küçük çizimleridir.
var flags = func() map[string]func(x, y float64) int {
	across := func(colors ...int) func(x, y float64) int { // yan yana şeritler
		return func(x, _ float64) int { return colors[int((x+1)/2*float64(len(colors)))] }
	}
	down := func(colors ...int) func(x, y float64) int { // alt alta şeritler
		return func(_, y float64) int { return colors[int((y+1)/2*float64(len(colors)))] }
	}
	// disc yuvarlaktır: en, boyun bir buçuk katıdır.
	disc := func(x, y, cx, cy, r float64) bool { dx, dy := (x-cx)*1.5, y-cy; return dx*dx+dy*dy < r*r }
	const white, red, yellow, green, sky, blue, black = 1, 2, 5, 7, 9, 10, 16
	return map[string]func(x, y float64) int{
		"TÜRKİYE": func(x, y float64) int {
			if disc(x, y, -0.25, 0, 0.52) && !disc(x, y, -0.13, 0, 0.42) || disc(x, y, 0.2, 0, 0.16) {
				return white
			}
			return red
		},
		"ARJANTİN": func(x, y float64) int {
			if disc(x, y, 0, 0, 0.22) {
				return yellow
			}
			return down(sky, white, sky)(x, y)
		},
		"BREZİLYA": func(x, y float64) int {
			switch {
			case disc(x, y, 0, 0, 0.4):
				return blue
			case max(x, -x)/0.85+max(y, -y)/0.8 < 1:
				return yellow
			}
			return green
		},
		"FRANSA":  across(blue, white, red),
		"İSPANYA": down(red, yellow, yellow, red),
		"İNGİLTERE": func(x, y float64) int {
			if max(x, -x) < 0.14 || max(y, -y) < 0.21 {
				return red
			}
			return white
		},
		"PORTEKİZ": func(x, y float64) int {
			switch {
			case disc(x, y, -0.2, 0, 0.32):
				return yellow
			case x < -0.2:
				return green
			}
			return red
		},
		"ALMANYA":  down(black, red, yellow),
		"HOLLANDA": down(red, white, blue),
		"FAS": func(x, y float64) int {
			if disc(x, y, 0, 0, 0.4) && !disc(x, y, 0, 0, 0.22) {
				return green
			}
			return red
		},
		"JAPONYA": func(x, y float64) int {
			if disc(x, y, 0, 0, 0.55) {
				return red
			}
			return white
		},
		"SENEGAL": func(x, y float64) int {
			if disc(x, y, 0, 0, 0.25) {
				return green
			}
			return across(green, yellow, red)(x, y)
		},
	}
}()
