package sim

// MaxTeam bir takımın en çok kaç kişi olabileceğidir (kaleci dahil).
const MaxTeam = 7

// Rules bir maçın ayarlarıdır. Online maçta ağdan da gelir.
type Rules struct {
	Players int  // takım başına oyuncu, kaleci dahil
	Halves  int  // kaç devre oynanacağı
	Seconds int  // bir devrenin süresi
	Goals   int  // bu gole ulaşan kazanır ve maç biter; 0 ise sınır yok
	Crazy   bool `json:",omitempty"` // trol modu
	// Banned trol modunda kapatılan eşya ve olaylardır (bkz. AllPicks); 0 ise
	// hepsi açıktır, böylece eski kayıtlarda ve yeni eşyalarda seçim bozulmaz.
	Banned uint64 `json:",omitempty"`
	// Wait trol modunda sahadaki olay bitince yenisine kadar geçen süredir
	// (sn); eski kayıtlarda yoktur, 0 ise EventWait sayılır.
	Wait int `json:",omitempty"`
}

// DefaultRules başka ayar seçilmediğinde oynanan maçtır.
var DefaultRules = Rules{Players: TeamSize, Halves: 2, Seconds: HalfLength}

// Repair boş ya da oynanamayacak değerleri düzeltir.
func (r *Rules) Repair() {
	fix := func(v *int, lo, hi, zero int) {
		if *v == 0 {
			*v = zero
		}
		*v = min(hi, max(lo, *v))
	}
	fix(&r.Players, 2, MaxTeam, DefaultRules.Players)
	fix(&r.Halves, 1, 9, DefaultRules.Halves)
	fix(&r.Seconds, 1, 900, DefaultRules.Seconds)
	fix(&r.Goals, 0, 99, 0)
	if r.Banned &= AllPicks; !r.Crazy {
		r.Banned, r.Wait = 0, 0
	} else {
		fix(&r.Wait, 1, 60, EventWait)
	}
}

// SetRules maçın ayarlarını değiştirir ve takımları baştan kurar. SetLineup'tan
// ve ilk Step'ten önce çağrılmalıdır.
func (m *Match) SetRules(r Rules) {
	r.Repair()
	m.Rules, m.HalfLength = r, float64(r.Seconds)
	m.Players = make([]Player, 2*r.Players)
	for i := range m.Players {
		p := &m.Players[i]
		p.Team, p.Slot, p.Stamina = Team(i/r.Players), i%r.Players, 1
	}
	if r.Crazy {
		m.startCraze()
	}
	for t := range m.shapes {
		m.SetLineup(Team(t), NeutralLineup())
	}
}

// Played maçta oynanmış süredir (sn).
func (m *Match) Played() float64 { return float64(m.Half-1)*m.HalfLength + m.Clock }

// decided gol sınırına ulaşıldığını söyler.
func (m *Match) decided() bool {
	return m.Rules.Goals > 0 && max(m.Score[0], m.Score[1]) >= m.Rules.Goals
}

// index oyuncunun Players içindeki yeridir.
func (m *Match) index(t Team, slot int) int { return int(t)*m.Rules.Players + slot }

// front santrayı yapan oyuncudur: forvet, atıldıysa en öndeki oyuncu.
func (m *Match) front(t Team) int {
	for s := min(m.Rules.Players, TeamSize) - 1; s > 0; s-- {
		if i := m.index(t, s); m.Players[i].Out == OnPitch {
			return i
		}
	}
	return m.index(t, m.Rules.Players-1)
}

// squadSlots kalabalık olmayan takımlarda kadrodaki beş kişiden hangilerinin
// oynayacağıdır.
var squadSlots = [TeamSize][]int{2: {0, 4}, 3: {0, 1, 4}, 4: {0, 1, 2, 4}}

// SquadSlot players kişilik takımda slot numaralı oyuncunun kadrodaki yeridir.
// TeamSize ve sonrası yedeklerdir.
func SquadSlot(players, slot int) int {
	if players < TeamSize {
		return squadSlots[players][slot]
	}
	return slot
}
