package team

import "slices"

// Item taraftarların tribünde kullandığı bir eşyadır.
type Item int

const (
	Scarf Item = iota
	Flags
	Cap
	Whistle
	Drum
	Paint
	Wig
	Megaphone
	Snare     // yeni eşyalar sona eklenir: kayıtlar sırayı tutar
	ItemCount = iota
)

const (
	startFans = 45
	minFans   = 20
	maxFans   = 999
)

// Goods eşyaların adı, açıklaması ve fiyatıdır.
var Goods = [ItemCount]struct {
	Name, Note string
	Price      int
}{
	Scarf:     {"Atkı", "Takım renklerinde", 0},
	Flags:     {"Bayrak", "Çizdiğin bayrağı sallarlar", 0},
	Cap:       {"Şapka", "Takım renginde şapka", 80},
	Whistle:   {"Düdük", "Tezahürata düdük katar", 120},
	Paint:     {"Yüz boyası", "İki renk yanak boyası", 120},
	Drum:      {"Davul", "Önde davulcular çalar", 0},
	Snare:     {"Trampet", "Davulun yanında trampet", 0},
	Wig:       {"Renkli peruk", "Kabarık ve takım renginde", 250},
	Megaphone: {"Megafon", "Amigo daha sık tezahürat başlatır", 300},
}

func (c *Club) OwnsItem(i Item) bool { return slices.Contains(c.Gear, i) }
func (c *Club) Wears(i Item) bool    { return slices.Contains(c.Worn, i) }

// BuyItem eşyayı alır ve hemen tribüne dağıtır.
func (c *Club) BuyItem(i Item) error {
	if c.OwnsItem(i) {
		return ErrOwned
	}
	if !c.CanPay(Goods[i].Price) {
		return ErrCoins
	}
	c.pay(Goods[i].Price)
	c.Gear, c.Worn = append(c.Gear, i), append(c.Worn, i)
	return nil
}

// ToggleItem alınmış eşyayı tribüne dağıtır ya da toplar.
func (c *Club) ToggleItem(i Item) {
	if c.Wears(i) {
		c.Worn = slices.DeleteFunc(c.Worn, func(w Item) bool { return w == i })
	} else if c.OwnsItem(i) {
		c.Worn = append(c.Worn, i)
	}
}

func known(list []Item) (out []Item) {
	for _, i := range list {
		if i >= 0 && i < ItemCount && !slices.Contains(out, i) {
			out = append(out, i)
		}
	}
	return out
}
