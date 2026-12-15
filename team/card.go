// Package team oyuncunun kendi takımını içerir: kartlar, kadrolar, para,
// çizimler ve tribün eşyaları. Çizim kütüphanesine bağımlı değildir.
package team

import (
	"math/rand/v2"

	"futbol/sim"
)

// Role oyuncunun asıl mevkisidir.
type Role int

const (
	Keeper Role = iota
	Defender
	Midfielder
	Forward
)

var RoleNames = [...]string{"Kaleci", "Defans", "Orta saha", "Forvet"}

// Tier kartın rengidir.
type Tier int

const (
	Bronze Tier = iota
	Silver
	Gold
	Legend
)

var TierNames = [...]string{"Bronz", "Gümüş", "Altın", "Efsane"}

// Card bir futbolcudur. Havuzdaki herkes uydurmadır; gerçek
// oyuncular yalnızca rakiplerdedir (Rivals) ve ID'leri 0'dır.
type Card struct {
	ID   int // 1'den başlar; 0 boş yer demektir
	Name string
	Role Role
	sim.Sheet
	Skin, Hair, Cut int // görünüş: ten, saç rengi, saç biçimi
}

// Görünüş seçeneklerinin sayısı; renkleri game paketi bilir.
const (
	Skins = 5
	Hairs = 6
	Cuts  = 5
)

// Yetenek adları ve kısa açıklamaları.
var (
	TraitNames = [sim.TraitCount]string{"", "Roket Şut", "Top Cambazı", "Duvar", "Motor", "Maestro", "Kedi", "Soğukkanlı", "Rüzgâr"}
	TraitNotes = [sim.TraitCount]string{
		"Özel yeteneği yok",
		"Şutları daha sert",
		"Topla koşarken yavaşlamaz",
		"Daha uzaktan top kapar",
		"Deparda az yorulur",
		"Pasları sert ve şaşmaz",
		"Kalede çabuk tepki verir",
		"Çabuk ve isabetli vurur",
		"Deparı daha hızlı",
	}
)

// StatNames kartta görünen özelliklerin kısaltmalarıdır; Stats ile aynı sırada.
var StatNames = [...]string{"HIZ", "ŞUT", "PAS", "DEF", "DAY", "KAL"}

func (c Card) Stats() [6]int {
	r := c.Ratings
	return [6]int{r.Pace, r.Shot, r.Pass, r.Defence, r.Stamina, r.Keeping}
}

// weights özelliklerin mevkiye göre genel puandaki ağırlığıdır (toplam 100).
var weights = [...][6]int{
	Keeper:     {8, 0, 12, 10, 5, 65},
	Defender:   {20, 5, 15, 45, 15, 0},
	Midfielder: {20, 15, 35, 10, 20, 0},
	Forward:    {30, 45, 10, 0, 15, 0},
}

// Overall kartın genel puanıdır.
func (c Card) Overall() int {
	sum := 50 // yuvarlama
	for i, v := range c.Stats() {
		sum += v * weights[c.Role][i]
	}
	return sum / 100
}

func (c Card) Tier() Tier {
	switch o := c.Overall(); {
	case o >= 88:
		return Legend
	case o >= 81:
		return Gold
	case o >= 74:
		return Silver
	}
	return Bronze
}

// Price satın alma ücretidir; iyi oyuncu giderek daha pahalıdır.
func (c Card) Price() int {
	d := max(0, c.Overall()-66)
	return (60 + 3*d*d) / 10 * 10
}

// SellPrice satarken geri alınan paradır.
func (c Card) SellPrice() int { return c.Price() * 6 / 10 / 10 * 10 }

// fit oyuncu mevkisi dışında oynayınca özelliklerine uygulanan orandır.
func fit(has, plays Role) float64 {
	if has == plays {
		return 1
	}
	if has == Keeper || plays == Keeper {
		return 0.7
	}
	if has-plays == 1 || plays-has == 1 {
		return 0.96
	}
	return 0.9
}

// At oyuncunun verilen mevkide maça çıkacağı halidir.
func (c Card) At(r Role) sim.Sheet {
	k := fit(c.Role, r)
	s := c.Sheet
	for _, v := range []*int{&s.Ratings.Pace, &s.Ratings.Shot, &s.Ratings.Pass, &s.Ratings.Defence, &s.Ratings.Stamina, &s.Ratings.Keeping} {
		*v = int(float64(*v)*k + 0.5)
	}
	return s
}

// row havuzun elle yazılan kısmıdır. Özelliklerin ayrıntısı bundan türer.
type row struct {
	name    string
	role    Role
	overall int
	trait   sim.Trait
}

// starters yeni takımın ilk oyuncularıdır: havuzun başındaki altı kart.
const starters = 6

// rows oyuncu havuzudur. Kayıtlar kart numarası tuttuğu için sıra
// değişmemeli, yeni oyuncular sona eklenmelidir.
var rows = []row{
	{"Tuna Kayalı", Keeper, 73, sim.NoTrait},
	{"Ilgaz Demirbaş", Defender, 72, sim.NoTrait},
	{"Pars Yelkenci", Midfielder, 72, sim.NoTrait},
	{"Deniz Akçay", Midfielder, 73, sim.Engine},
	{"Koray Tezcanlı", Forward, 73, sim.NoTrait},
	{"Bora Selvi", Defender, 70, sim.NoTrait},

	{"Yaman Gökçe", Keeper, 70, sim.NoTrait},
	{"Rüzgar Altınok", Keeper, 78, sim.Cat},
	{"Mirza Kalender", Keeper, 83, sim.NoTrait},
	{"Asil Topraksu", Keeper, 87, sim.Cat},
	{"Viktor Lundmark", Keeper, 91, sim.Cat},

	{"Çınar Hisarlı", Defender, 74, sim.Wall},
	{"Atlas Yurtseven", Defender, 76, sim.NoTrait},
	{"Doruk Sancaktar", Defender, 78, sim.Engine},
	{"Baran Çelebioğlu", Defender, 80, sim.Wall},
	{"Teo Marchetti", Defender, 82, sim.Maestro},
	{"Savaş Karadağlı", Defender, 85, sim.Wall},
	{"Emeka Oduya", Defender, 88, sim.Wind},
	{"Göktürk Aslanbey", Defender, 91, sim.Wall},

	{"Eymen Suvari", Midfielder, 70, sim.Dribbler},
	{"Kuzey Fidan", Midfielder, 75, sim.NoTrait},
	{"Lucas Ferradal", Midfielder, 77, sim.Maestro},
	{"Onat Bayraktutan", Midfielder, 78, sim.Engine},
	{"Sarp Denizer", Midfielder, 80, sim.Rocket},
	{"Kenji Moritake", Midfielder, 82, sim.Dribbler},
	{"Alaz Korkutan", Midfielder, 84, sim.Maestro},
	{"Idris Benhalim", Midfielder, 86, sim.Wind},
	{"Mete Uluhan", Midfielder, 89, sim.Maestro},
	{"Rafael Quintero", Midfielder, 92, sim.Dribbler},

	{"Cenk Pehlivan", Forward, 70, sim.Rocket},
	{"Arın Yıldırgan", Forward, 75, sim.Wind},
	{"Poyraz Ateşli", Forward, 77, sim.NoTrait},
	{"Jonas Reinholt", Forward, 79, sim.Cool},
	{"Efe Sarıkaya", Forward, 80, sim.Rocket},
	{"Kaan Tunçbilek", Forward, 82, sim.Dribbler},
	{"Malik Sowande", Forward, 85, sim.Wind},
	{"Toprak Ejderoğlu", Forward, 87, sim.Rocket},
	{"Dario Velasco", Forward, 90, sim.Cool},
	{"Alp Bozkurtlar", Forward, 93, sim.Rocket},
}

// profile mevkinin tipik özellik dağılımıdır (genel puana eklenir).
var profile = [...][6]int{
	Keeper:     {-12, -30, -4, -8, -6, 5},
	Defender:   {-2, -14, -5, 5, 2, -45},
	Midfielder: {-1, -3, 4, -6, 2, -45},
	Forward:    {3, 4, -6, -22, -3, -45},
}

// Pool bütün oyunculardır; Pool[i].ID == i+1.
var Pool = func() []Card {
	list := make([]Card, len(rows))
	for i, r := range rows {
		list[i] = newCard(r, uint64(i+1), 2026)
		list[i].ID = i + 1
	}
	return list
}()

// newCard özelliklerin ayrıntısını tohumdan türetir: her açılışta aynı çıkar.
func newCard(r row, seed, stream uint64) Card {
	rng := rand.New(rand.NewPCG(seed, stream))
	c := Card{Name: r.name, Role: r.role}
	c.Trait = r.trait
	c.Skin, c.Hair, c.Cut = rng.IntN(Skins), rng.IntN(Hairs), rng.IntN(Cuts)
	stats := []*int{&c.Ratings.Pace, &c.Ratings.Shot, &c.Ratings.Pass, &c.Ratings.Defence, &c.Ratings.Stamina, &c.Ratings.Keeping}
	for k, v := range stats {
		*v = min(99, max(10, r.overall+profile[r.role][k]+rng.IntN(13)-6))
	}
	// Rastgele dağılım genel puanı kaydırır; en ağırlıklı özellikle düzelt.
	main := 0
	for k, w := range weights[r.role] {
		if w > weights[r.role][main] {
			main = k
		}
	}
	for n := 0; n < 40 && c.Overall() != r.overall; n++ {
		step := 1
		if c.Overall() > r.overall {
			step = -1
		}
		v := stats[main]
		if n >= 12 || *v+step > 99 { // ana özellik tavana vurduysa ötekiler
			v = stats[rng.IntN(5)]
		}
		*v = min(99, max(10, *v+step))
	}
	return c
}

// Find kartı numarasıyla bulur.
func Find(id int) (Card, bool) {
	if id < 1 || id > len(Pool) {
		return Card{}, false
	}
	return Pool[id-1], true
}
