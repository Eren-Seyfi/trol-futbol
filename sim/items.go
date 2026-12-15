package sim

import "math/bits"

// ItemKind sahaya atılan eşyadır.
type ItemKind int

// Sıra kayıtlı ayarlarda (Rules.Banned) ve ağda kullanılır: yeni eşya sona,
// ItemKinds'ın hemen önüne eklenir.
const (
	NoItem ItemKind = iota
	Tomato
	Egg
	Pie
	Watermelon
	Orange
	IceCream
	Snowball
	WaterBalloon
	Cabbage
	Pizza
	Simit
	Burger
	Corn
	Fish
	Banana
	Soap
	Butter
	Skateboard
	Marbles
	Slipper
	Boot
	Sock
	Cap
	Paper
	Pillow
	Teddy
	Duck
	Chicken
	Phone
	Umbrella
	Vuvuzela
	Guitar
	Bucket
	Pan
	Plunger
	ToiletSeat
	Chair
	Cactus
	Bowling
	Anvil
	ItemKinds
)

// ItemStat bir eşyanın sahada ne yaptığıdır.
type ItemStat struct {
	Down  float64 // çarptığı oyuncu kaç saniye yerde kalır
	Reach float64 // etki alanı; 1 olağan
	Hurt  float64 // sakatlama olasılığı
	Splat bool    // yere yapışıp dağılır
	Slick bool    // çarpmaz; yerde kalır, basan kayar
}

// ItemStats bütün eşyaların özellikleridir.
var ItemStats = [ItemKinds]ItemStat{
	Tomato:       {Down: 1.0, Reach: 1, Hurt: 0.1, Splat: true},
	Egg:          {Down: 1.0, Reach: 1, Hurt: 0.1, Splat: true},
	Pie:          {Down: 1.3, Reach: 1.4, Hurt: 0.05, Splat: true},
	Watermelon:   {Down: 2.0, Reach: 1.4, Hurt: 0.3, Splat: true},
	Orange:       {Down: 0.9, Reach: 1, Hurt: 0.15, Splat: true},
	IceCream:     {Down: 0.9, Reach: 1, Hurt: 0.05, Splat: true},
	Snowball:     {Down: 0.8, Reach: 1.2, Hurt: 0.05, Splat: true},
	WaterBalloon: {Down: 0.7, Reach: 1.8, Hurt: 0.05, Splat: true},
	Cabbage:      {Down: 1.2, Reach: 1, Hurt: 0.2},
	Pizza:        {Down: 1.0, Reach: 1.2, Hurt: 0.05},
	Simit:        {Down: 0.8, Reach: 1, Hurt: 0.1},
	Burger:       {Down: 0.9, Reach: 1, Hurt: 0.1},
	Corn:         {Down: 0.9, Reach: 1, Hurt: 0.15},
	Fish:         {Down: 1.2, Reach: 1, Hurt: 0.1},
	Banana:       {Down: 1.3, Reach: 1, Hurt: 0.2, Slick: true},
	Soap:         {Down: 1.1, Reach: 1, Hurt: 0.15, Slick: true},
	Butter:       {Down: 1.0, Reach: 1.2, Hurt: 0.1, Slick: true},
	Skateboard:   {Down: 1.6, Reach: 1.2, Hurt: 0.35, Slick: true},
	Marbles:      {Down: 1.2, Reach: 1.5, Hurt: 0.2, Slick: true},
	Slipper:      {Down: 2.4, Reach: 1, Hurt: 0.2},
	Boot:         {Down: 1.8, Reach: 1, Hurt: 0.35},
	Sock:         {Down: 1.5, Reach: 1.8, Hurt: 0}, // kokusu yayılır
	Cap:          {Down: 0.5, Reach: 1, Hurt: 0},
	Paper:        {Down: 0.8, Reach: 1, Hurt: 0},
	Pillow:       {Down: 0.6, Reach: 1.2, Hurt: 0},
	Teddy:        {Down: 0.7, Reach: 1, Hurt: 0},
	Duck:         {Down: 1.0, Reach: 1, Hurt: 0.1},
	Chicken:      {Down: 1.0, Reach: 1, Hurt: 0.1},
	Phone:        {Down: 1.4, Reach: 1, Hurt: 0.3},
	Umbrella:     {Down: 1.2, Reach: 1.2, Hurt: 0.25},
	Vuvuzela:     {Down: 1.2, Reach: 1, Hurt: 0.2},
	Guitar:       {Down: 2.0, Reach: 1.2, Hurt: 0.35},
	Bucket:       {Down: 1.6, Reach: 1, Hurt: 0.25},
	Pan:          {Down: 2.6, Reach: 1, Hurt: 0.3},
	Plunger:      {Down: 1.3, Reach: 1, Hurt: 0.1},
	ToiletSeat:   {Down: 1.7, Reach: 1.2, Hurt: 0.25},
	Chair:        {Down: 2.0, Reach: 1.3, Hurt: 0.4},
	Cactus:       {Down: 1.4, Reach: 1, Hurt: 0.6},
	Bowling:      {Down: 2.6, Reach: 1, Hurt: 0.5},
	Anvil:        {Down: 3.2, Reach: 1.1, Hurt: 0.6},
}

// Trol modunda eşyalar gibi açılıp kapanan olaylar. Numaraları sondan başlar ki
// yeni eşyalarla çakışmasın; kümedeki bitleri de budur.
const (
	DogComes   ItemKind = 60 + iota // köpek topu çalar
	CatComes                        // kedi gezer
	FansInvade                      // taraftar sahaya dalar
	Tricks                          // tekme ve çalım
)

// AllPicks trol modunda seçilebilen her şeydir.
const AllPicks = AllItems | 1<<DogComes | 1<<CatComes | 1<<FansInvade | 1<<Tricks

// Picks seçilebilenlerin listesidir: önce olaylar, sonra eşyalar.
func Picks() []ItemKind {
	list := []ItemKind{DogComes, FansInvade, Tricks, CatComes}
	for k := Tomato; k < ItemKinds; k++ {
		list = append(list, k)
	}
	return list
}

// AllItems bütün eşyaların kümesidir; her eşyanın biti numarasıdır.
const AllItems uint64 = 1<<ItemKinds - 1<<Tomato

// Allows eşyanın bu maçta atılabileceğini, olayın yaşanabileceğini söyler.
func (r *Rules) Allows(k ItemKind) bool { return r.Banned>>k&1 == 0 }

// ItemCount bu maçta atılabilecek çeşit sayısıdır.
func (r *Rules) ItemCount() int { return bits.OnesCount64(AllItems &^ r.Banned) }

// PickCount açık olan eşya ve olayların sayısıdır.
func (r *Rules) PickCount() int { return bits.OnesCount64(AllPicks &^ r.Banned) }

// pickItem seçili eşyalardan birini rastgele seçer; hiç yoksa NoItem döner.
func (m *Match) pickItem() ItemKind {
	n := m.Rules.ItemCount()
	if n == 0 {
		return NoItem
	}
	n = m.rng.IntN(n)
	for k := Tomato; k < ItemKinds; k++ {
		if !m.Rules.Allows(k) {
			continue
		}
		if n == 0 {
			return k
		}
		n--
	}
	return NoItem
}
