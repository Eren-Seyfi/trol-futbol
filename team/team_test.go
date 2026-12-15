package team

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"futbol/sim"
)

func TestPool(t *testing.T) {
	names, sheets := map[string]bool{}, map[sim.Sheet]string{}
	tiers := [4]int{}
	for i, c := range Pool {
		if c.ID != i+1 || c.Overall() != rows[i].overall {
			t.Errorf("%s: numara %d, puan %d (istenen %d)", c.Name, c.ID, c.Overall(), rows[i].overall)
		}
		if names[c.Name] || sheets[c.Sheet] != "" {
			t.Errorf("%s başka bir kartla aynı", c.Name)
		}
		names[c.Name], sheets[c.Sheet] = true, c.Name
		tiers[c.Tier()]++
		for k, v := range c.Stats() {
			if v < 10 || v > 99 {
				t.Errorf("%s %s = %d", c.Name, StatNames[k], v)
			}
		}
	}
	for k, n := range tiers {
		if n == 0 {
			t.Errorf("%s kart yok", TierNames[k])
		}
	}
	for r, w := range weights {
		sum := 0
		for _, v := range w {
			sum += v
		}
		if sum != 100 {
			t.Errorf("%s ağırlıkları %d", RoleNames[r], sum)
		}
	}
}

func full(t *testing.T, c *Club) {
	t.Helper()
	for i, s := range c.Squads {
		seen := map[int]bool{}
		for k, id := range s.Slots {
			if !c.Has(id) || seen[id] {
				t.Fatalf("kadro %d yer %d: %d", i, k, id)
			}
			seen[id] = true
		}
		if card, _ := Find(s.Slots[0]); card.Role != Keeper {
			t.Fatalf("kadro %d: kalede %s var", i, card.Name)
		}
	}
}

func TestBuySellAndSquads(t *testing.T) {
	c := New()
	full(t, c)
	if c.Buy(1) != ErrOwned || c.Buy(0) == nil || c.Buy(999) == nil {
		t.Error("geçersiz alım kabul edildi")
	}
	star := len(Pool)
	if c.Buy(star) != ErrCoins {
		t.Error("para yetmeden alındı")
	}
	c.Coins = 5000
	before := c.Strength(0)
	if err := c.Buy(star); err != nil || c.Coins != 5000-Pool[star-1].Price() {
		t.Fatal(err, c.Coins)
	}
	last := sim.TeamSize - 1
	out := c.Squads[0].Slots[last]
	c.Place(0, last, star)
	if c.Squads[0].Slots[last] != star || c.Strength(0) <= before {
		t.Error("yıldız kadroya girmedi ya da güç artmadı")
	}
	c.Place(0, 1, star) // kadrodaki oyuncu yer değiştirir
	full(t, c)
	if err := c.Sell(star); err != nil {
		t.Fatal(err)
	}
	full(t, c)
	if c.Coins >= 5000 || c.Has(star) {
		t.Error("al-sat para kazandırmamalı")
	}
	if err := c.Sell(out); err != nil {
		t.Fatal(err)
	}
	if c.Sell(c.Owned[1]) != ErrFew {
		t.Error("beşten az oyuncu kaldı")
	}
	full(t, c)
}

func TestAutoFillKeepsPlayersInPosition(t *testing.T) {
	c := New()
	c.Owned = []int{1, 10, 13, 17, 21, 27, 28, 37}
	c.AutoFill(0)
	for k, id := range c.Squads[0].Slots {
		p, _ := Find(id)
		if want := RoleAt(c.Squads[0].Shape, k); p.Role != want {
			t.Errorf("%s (%s) %s yerinde", p.Name, RoleNames[p.Role], RoleNames[want])
		}
	}
}

func TestLastKeeperStays(t *testing.T) {
	c := New()
	if c.Sell(1) != ErrGoal {
		t.Error("tek kaleci satıldı")
	}
}

func TestEveryPlayerIsBuyableAfterSomeWins(t *testing.T) {
	c := New()
	for range 25 {
		c.Finish(Result{For: 3, Against: 1, Level: sim.Normal, Length: 1})
	}
	for _, p := range Pool {
		if p.Price() > c.Coins || p.Price() < 60 {
			t.Errorf("%s: %d (25 galibiyet %d)", p.Name, p.Price(), c.Coins)
		}
	}
	if c.Won != 25 || c.Fans <= startFans {
		t.Error("galibiyetler işlenmedi")
	}
}

func TestLineupUsesPositions(t *testing.T) {
	c := New()
	c.Coins = 9000
	c.Place(0, 1, 5) // forvet defansta
	natural, _ := Find(5)
	if got := c.Lineup().Sheets[1].Ratings.Pace; got >= natural.Ratings.Pace {
		t.Errorf("mevki dışı oyuncu ceza almadı: %d", got)
	}
}

func TestSaveRoundTripAndRepair(t *testing.T) {
	c := New()
	c.Coins = 900
	c.BuyItem(Cap)
	c.Logo.Dot(3, 3, 2, 4, true)
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var back Club
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	back.Repair()
	if !reflect.DeepEqual(*c, back) {
		t.Errorf("kayıt değişti:\n%+v\n%+v", *c, back)
	}
	broken := Club{Name: "  çok çok uzun bir takım adı ", Owned: []int{5, 5, 77, -1}, Active: 9, Coins: -4,
		Version: clubVersion, Worn: []Item{Drum, 40}, Squads: [SquadCount]Squad{{Shape: 12, Slots: [5]int{0, 5, 5, 5, 5}}}, Logo: Art{W: 3}}
	broken.Repair()
	full(t, &broken)
	if broken.Name != "çok çok uzun" || len(broken.Worn) != 0 || !broken.Logo.valid(LogoArt) || broken.Coins != 0 {
		t.Errorf("onarılmadı: %+v", broken)
	}
}

func TestItems(t *testing.T) {
	c := New()
	c.Coins = Goods[Cap].Price
	if c.BuyItem(Cap) != nil || !c.Wears(Cap) || c.Coins != 0 {
		t.Error("şapka alınamadı")
	}
	if c.BuyItem(Megaphone) != ErrCoins || c.BuyItem(Cap) != ErrOwned {
		t.Error("geçersiz alım kabul edildi")
	}
	c.ToggleItem(Cap)
	c.ToggleItem(Megaphone) // alınmamış
	if c.Wears(Cap) || c.Wears(Megaphone) || !c.OwnsItem(Cap) {
		t.Error("eşya açma kapama hatalı")
	}
}

func TestPaint(t *testing.T) {
	a := NewArt(LogoArt)
	a.Line(0, 0, 23, 11, 1, 2, false)
	for x := range 24 { // her sütunda boşluk kalmamalı
		if !slices.ContainsFunc([]int{x / 2, x/2 + 1, x/2 - 1}, func(y int) bool { return a.At(x, y) == 2 }) {
			t.Fatalf("çizgi %d. sütunda koptu", x)
		}
	}
	b := NewArt(LogoArt)
	b.Dot(2, 5, 1, 3, true)
	if b.At(2, 5) != 3 || b.At(21, 5) != 3 {
		t.Error("ayna çalışmadı")
	}
	b.Dot(0, 0, 3, 4, false) // kenardan taşan fırça
	f := NewArt(FlagArt)
	f.Line(10, 0, 10, 19, 1, 1, false)
	f.Fill(0, 0, 6)
	f.Fill(-1, 3, 5)
	f.Fill(0, 0, 6)
	if f.At(9, 19) != 6 || f.At(11, 0) != 0 || f.At(10, 5) != 1 {
		t.Error("dolgu sınırı aştı")
	}
	for _, k := range []ArtKind{LogoArt, FlagArt} {
		for i, art := range Templates(k, New().Kit) {
			colours := map[byte]bool{}
			for _, p := range art.Pix {
				colours[p] = true
			}
			if !art.valid(k) || len(colours) < 2 {
				t.Errorf("şablon %d/%d hatalı", k, i)
			}
		}
	}
}

// Eski kayıtlarda davul satın alınıyordu: artık herkesin, parası geri döner.
func TestOldSaveGetsDrums(t *testing.T) {
	for _, c := range []struct {
		gear  []Item
		coins int
	}{{[]Item{Scarf}, 10}, {[]Item{Scarf, Drum}, 10 + oldDrumPrice}} {
		old := New()
		old.Version, old.Coins, old.Gear, old.Worn = 0, 10, c.gear, []Item{Scarf}
		old.Repair()
		old.Repair() // ikinci açılışta yeniden ödenmemeli
		if old.Coins != c.coins || !old.Wears(Drum) || !old.Wears(Snare) || len(old.Gear) != 3 {
			t.Errorf("%v: para %d, eşya %v", c.gear, old.Coins, old.Gear)
		}
	}
}

func TestUnlockGivesEverything(t *testing.T) {
	c := New()
	c.Unlock()
	if len(c.Owned) != len(Pool) || len(c.Gear) != int(ItemCount) || c.Fans != maxFans {
		t.Errorf("oyuncu %d, eşya %d, taraftar %d", len(c.Owned), len(c.Gear), c.Fans)
	}
	if fresh := New(); c.Strength(0) <= fresh.Strength(0) {
		t.Errorf("kadro en iyilerle kurulmadı: güç %d", c.Strength(0))
	}
	coins, id := c.Coins, Pool[len(Pool)-1].ID
	if err := c.Sell(id); err != nil {
		t.Fatal(err)
	}
	c.Coins = 0
	if err := c.Buy(id); err != nil || c.Coins != 0 {
		t.Errorf("parasız alamadı: %v, para %d (önce %d)", err, c.Coins, coins)
	}
	squads := c.Squads
	squads[0].Slots[1], squads[0].Slots[2] = squads[0].Slots[2], squads[0].Slots[1]
	c.Squads = squads
	c.ToggleItem(Wig)
	c.Unlock() // yeniden açılış kadroyu ve dağıtımı bozmaz
	if c.Squads != squads || c.Wears(Wig) {
		t.Error("ikinci açılış seçimleri değiştirdi")
	}
	if c.Finish(Result{For: 0, Against: 5, Length: 1}); c.Fans != maxFans {
		t.Errorf("tribün boşaldı: %d", c.Fans)
	}
}

func TestReservesFillBigTeams(t *testing.T) {
	c := New()
	seen := map[int]bool{}
	for k, card := range c.Cards() {
		if card.ID == 0 {
			continue
		}
		if seen[card.ID] || !c.Has(card.ID) {
			t.Errorf("%d. yerdeki %s iki kez ya da izinsiz oynuyor", k, card.Name)
		}
		seen[card.ID] = true
	}
	c.Owned = c.Owned[:0]
	for _, id := range c.Squads[c.Active].Slots {
		c.Owned = append(c.Owned, id)
	}
	if list := c.Cards(); list[4].ID == 0 || list[5].ID != 0 || list[6].ID != 0 {
		t.Errorf("yedeksiz takımın kadrosu: %v", list)
	}
	if l := c.Lineup(); l.Sheets[6].Ratings.Pace != youth {
		t.Error("altyapı oyuncusu gelmedi")
	}
}
