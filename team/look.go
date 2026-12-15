package team

import (
	"slices"

	"futbol/sim"
)

// Look takımın online maçta rakibe görünen yüzüdür. Oyuncu özellikleri
// gönderilmez: online maçta iki takım eşittir.
type Look struct {
	Name  string
	Kit   Kit
	Logo  Art
	Flag  Art
	Cards [sim.SquadSize]int // Club.Cards sırasıyla
	Worn  []Item
	Fans  int
}

func (c *Club) Look() Look {
	l := Look{Name: c.Name, Kit: c.Kit, Logo: c.Logo.Clone(), Flag: c.Flag.Clone(),
		Worn: slices.Clone(c.Worn), Fans: c.Fans}
	for i, card := range c.Cards() {
		l.Cards[i] = card.ID
	}
	return l
}

// Repair ağdan gelen görünüşü güvenle çizilebilir hale getirir.
func (l *Look) Repair() {
	fresh := New()
	if l.Name = CleanName(l.Name); l.Name == "" {
		l.Name = fresh.Name
	}
	l.Kit.repair(fresh.Kit)
	if !l.Logo.valid(LogoArt) {
		l.Logo = fresh.Logo
	}
	if !l.Flag.valid(FlagArt) {
		l.Flag = fresh.Flag
	}
	for i, id := range l.Cards {
		if _, ok := Find(id); !ok {
			l.Cards[i] = 0
		}
	}
	l.Worn = known(l.Worn)
	l.Fans = min(maxFans, max(minFans, l.Fans))
}
