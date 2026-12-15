package team

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"futbol/sim"
)

const (
	SquadCount  = 3
	MaxName     = 12
	DefaultName = "YILDIZLAR"
	startCoins  = 500

	// clubVersion kaydın biçimidir. 1: davul ve trampet herkesin oldu.
	clubVersion  = 1
	oldDrumPrice = 200
)

// Squad kaydedilmiş bir ilk beştir. Slots kart numaralarıdır, 0 boş yer.
type Squad struct {
	Shape sim.Shape
	Slots [sim.TeamSize]int
}

// Club oyuncunun takımıdır.
type Club struct {
	Version int
	Name    string
	Kit     Kit
	Logo    Art
	Flag    Art
	Coins   int
	Owned   []int
	Squads  [SquadCount]Squad
	Active  int // maça çıkan kadro
	Fans    int
	Gear    []Item // satın alınan tribün eşyaları
	Worn    []Item // tribünde kullanılanlar

	Won, Drawn, Lost int

	League *League `json:",omitempty"` // lig ilk açıldığında kurulur

	Test bool `json:",omitempty"` // test modunun takımı: Unlock'a bak
}

// New yeni bir takım kurar.
func New() *Club {
	c := &Club{Version: clubVersion, Name: DefaultName, Coins: startCoins, Fans: startFans, Kit: Kit{Main: 2, Trim: 1, Keeper: 5, Pattern: Plain}}
	c.Logo, c.Flag = Templates(LogoArt, c.Kit)[0], Templates(FlagArt, c.Kit)[0]
	for id := range starters {
		c.Owned = append(c.Owned, id+1)
	}
	c.Gear, c.Worn = []Item{Scarf, Flags, Drum, Snare}, []Item{Scarf, Flags, Drum, Snare}
	for i := range c.Squads {
		c.Squads[i].Shape = sim.Shape(i)
		c.AutoFill(i)
	}
	return c
}

// Role dizilişte verilen yerin mevkisidir.
func RoleAt(s sim.Shape, slot int) Role {
	if slot == 0 {
		return Keeper
	}
	switch x := s.Spots()[slot].X; {
	case x < 0.34:
		return Defender
	case x < 0.5:
		return Midfielder
	}
	return Forward
}

func (c *Club) Has(id int) bool { return slices.Contains(c.Owned, id) }

var (
	ErrCoins = errors.New("Paran yetmiyor")
	ErrOwned = errors.New("Zaten takımında")
	ErrFew   = errors.New("En az beş oyuncu kalmalı")
	ErrGoal  = errors.New("Son kalecini satamazsın")
)

// CanPay paranın yettiğini bildirir; test modunda hep yeter.
func (c *Club) CanPay(price int) bool { return c.Test || c.Coins >= price }

func (c *Club) pay(price int) {
	if !c.Test {
		c.Coins -= price
	}
}

// Unlock takımı test modunun takımı yapar: bütün oyuncular ve eşyalar onundur,
// tribün doludur, para bitmez. Daha önce açılmış takımda yalnızca eksikleri
// tamamlar; kadrolara ve dağıtılmış eşyalara dokunmaz.
func (c *Club) Unlock() {
	for _, p := range Pool {
		if !c.Has(p.ID) {
			c.Owned = append(c.Owned, p.ID)
		}
	}
	for i := range Item(ItemCount) {
		if !c.OwnsItem(i) {
			c.Gear, c.Worn = append(c.Gear, i), append(c.Worn, i)
		}
	}
	c.Fans = maxFans
	if !c.Test {
		c.Test = true
		for i := range c.Squads {
			c.AutoFill(i)
		}
	}
}

// Buy oyuncuyu takıma katar.
func (c *Club) Buy(id int) error {
	card, ok := Find(id)
	switch {
	case !ok || c.Has(id):
		return ErrOwned
	case !c.CanPay(card.Price()):
		return ErrCoins
	}
	c.pay(card.Price())
	c.Owned = append(c.Owned, id)
	return nil
}

// Sell oyuncuyu satar; kadrolarda boşalan yeri en uygun oyuncu doldurur.
func (c *Club) Sell(id int) error {
	card, ok := Find(id)
	if !ok || !c.Has(id) {
		return ErrOwned
	}
	if len(c.Owned) <= sim.TeamSize {
		return ErrFew
	}
	if card.Role == Keeper && !slices.ContainsFunc(c.Owned, func(o int) bool { k, _ := Find(o); return o != id && k.Role == Keeper }) {
		return ErrGoal
	}
	c.Coins += card.SellPrice()
	c.Owned = slices.DeleteFunc(c.Owned, func(o int) bool { return o == id })
	c.repairSquads()
	return nil
}

// Place oyuncuyu kadrodaki yere koyar. Oyuncu zaten kadrodaysa iki yer
// yer değiştirir.
func (c *Club) Place(squad, slot, id int) {
	if !c.Has(id) {
		return
	}
	s := &c.Squads[squad]
	if old := slices.Index(s.Slots[:], id); old >= 0 {
		s.Slots[old] = s.Slots[slot]
	}
	s.Slots[slot] = id
}

// score oyuncunun mevkideki değeridir.
func score(c Card, r Role) float64 { return float64(c.Overall()) * fit(c.Role, r) }

// AutoFill kadroyu eldeki en iyi oyuncularla baştan kurar.
func (c *Club) AutoFill(squad int) {
	s := &c.Squads[squad]
	s.Slots = [sim.TeamSize]int{}
	c.repairSquads()
	// Sırayla doldurmak iyi bir orta sahayı defansa çekebilir: toplam güç
	// artmayana dek her yere her oyuncu denenir.
	for better := true; better; {
		better = false
		for k := range s.Slots {
			for _, id := range c.Owned {
				old, before := s.Slots, c.total(squad)
				if c.Place(squad, k, id); c.total(squad) > before+1e-9 {
					better = true
				} else {
					s.Slots = old
				}
			}
		}
	}
}

// repairSquads satılmış ve yinelenen oyuncuları çıkarır, boş yerleri doldurur.
func (c *Club) repairSquads() {
	for i := range c.Squads {
		s := &c.Squads[i]
		if s.Shape < 0 || s.Shape >= sim.ShapeCount {
			s.Shape = 0
		}
		for k, id := range s.Slots {
			if !c.Has(id) || slices.Contains(s.Slots[:k], id) {
				s.Slots[k] = 0
			}
		}
		for k := range s.Slots {
			if s.Slots[k] != 0 {
				continue
			}
			best := 0.0
			for _, id := range c.Owned {
				card, _ := Find(id)
				if v := score(card, RoleAt(s.Shape, k)); v > best && !slices.Contains(s.Slots[:], id) {
					best, s.Slots[k] = v, 0
					s.Slots[k] = id
				}
			}
		}
	}
}

// Strength kadronun mevkilere göre ortalama gücüdür.
func (c *Club) Strength(squad int) int { return int(c.total(squad)/sim.TeamSize + 0.5) }

func (c *Club) total(squad int) float64 {
	s, sum := c.Squads[squad], 0.0
	for k, id := range s.Slots {
		card, _ := Find(id)
		sum += score(card, RoleAt(s.Shape, k))
	}
	return sum
}

// Card maça çıkan kadrodaki oyuncudur.
func (c *Club) Card(slot int) Card {
	card, _ := Find(c.Squads[c.Active].Slots[slot])
	return card
}

// Cards maça çıkan kadrodur; ilk beşten sonra yedekler gelir. Yedekler kadroda
// olmayan en iyi oyunculardır; yetmezse yeri boş (ID'si 0) kalır.
func (c *Club) Cards() (list [sim.SquadSize]Card) {
	for k := range sim.TeamSize {
		list[k] = c.Card(k)
	}
	for k := sim.TeamSize; k < len(list); k++ {
		best := 0.0
		for _, id := range c.Owned {
			card, _ := Find(id)
			taken := slices.ContainsFunc(list[:k], func(o Card) bool { return o.ID == id })
			if v := score(card, Midfielder); !taken && v > best {
				best, list[k] = v, card
			}
		}
	}
	return list
}

// youth boş kalan yedek yerinde oynayan altyapı oyuncusunun her özelliğidir.
const youth = 62

// Lineup seçili kadronun maç motoruna verilecek halidir.
func (c *Club) Lineup() sim.Lineup {
	s := c.Squads[c.Active]
	l := sim.Lineup{Shape: s.Shape}
	for k, card := range c.Cards() {
		switch {
		case card.ID == 0:
			l.Sheets[k].Ratings = sim.Ratings{Pace: youth, Shot: youth, Pass: youth, Defence: youth, Stamina: youth, Keeping: youth}
		case k < len(s.Slots):
			l.Sheets[k] = card.At(RoleAt(s.Shape, k))
		default:
			l.Sheets[k] = card.At(Midfielder)
		}
	}
	return l
}

// Result biten bir maçtır.
type Result struct {
	For, Against int
	Level        sim.Difficulty
	Length       float64 // oynanan sürenin varsayılan maça oranı
}

// Reward maçın kazandırdıklarıdır.
type Reward struct{ Coins, Fans int }

// Finish maçı takımın hanesine yazar.
func (c *Club) Finish(r Result) Reward {
	coins, fans := 30.0, -3
	switch {
	case r.For > r.Against:
		c.Won++
		coins, fans = 120, 12+2*min(5, r.For-r.Against)
	case r.For == r.Against:
		c.Drawn++
		coins, fans = 60, 3
	default:
		c.Lost++
	}
	coins += float64(10 * min(r.For, 6))
	coins *= []float64{0.75, 1, 1.5}[r.Level] * r.Length
	if c.Test { // tribün hep dolu kalır
		fans = 0
	}
	before := c.Fans
	c.Fans = min(maxFans, max(minFans, c.Fans+fans))
	c.Coins += int(coins)
	return Reward{int(coins), c.Fans - before}
}

// CleanName takım adını kaydedilebilir hale getirir.
func CleanName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	for utf8.RuneCountInString(s) > MaxName {
		_, n := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-n]
	}
	return strings.TrimSpace(s)
}

// Repair elle bozulmuş ya da eski bir kaydı oynanabilir hale getirir.
func (c *Club) Repair() {
	fresh := New()
	if c.Name = CleanName(c.Name); c.Name == "" {
		c.Name = fresh.Name
	}
	c.Kit.repair(fresh.Kit)
	if !c.Logo.valid(LogoArt) {
		c.Logo = fresh.Logo
	}
	if !c.Flag.valid(FlagArt) {
		c.Flag = fresh.Flag
	}
	var owned []int
	for _, id := range c.Owned {
		if _, ok := Find(id); ok && !slices.Contains(owned, id) {
			owned = append(owned, id)
		}
	}
	c.Owned = owned
	for _, id := range fresh.Owned { // eksikse başlangıç oyuncuları geri gelir
		isKeeper := func(o int) bool { k, _ := Find(o); return k.Role == Keeper }
		if !c.Has(id) && (len(c.Owned) < sim.TeamSize || !slices.ContainsFunc(c.Owned, isKeeper)) {
			c.Owned = append(c.Owned, id)
		}
	}
	if c.League != nil && !c.League.valid() {
		c.League = nil // takım listesi değişmiş ya da kayıt bozulmuş: yeniden başlar
	}
	c.Coins = max(0, c.Coins)
	c.Fans = min(maxFans, max(minFans, c.Fans))
	if c.Active < 0 || c.Active >= SquadCount {
		c.Active = 0
	}
	if c.Version < clubVersion {
		if c.OwnsItem(Drum) { // eskiden parayla alınıyordu
			c.Coins += oldDrumPrice
		}
		c.Gear, c.Worn = append(c.Gear, Drum, Snare), append(c.Worn, Drum, Snare)
		c.Version = clubVersion
	}
	c.Gear = known(c.Gear)
	c.Worn = slices.DeleteFunc(known(c.Worn), func(i Item) bool { return !slices.Contains(c.Gear, i) })
	c.repairSquads()
}
