package sim

// Ratings bir oyuncunun özellikleridir, 0..99. Neutral değerinde oyuncu
// takımının zorluk seviyesindeki gibi oynar.
type Ratings struct {
	Pace    int // hız
	Shot    int // şutun sertliği ve isabeti
	Pass    int // pasın isabeti ve sertliği
	Defence int // top kapma mesafesi ve hamle sonrası toparlanma
	Stamina int // deparın enerjiyi ne kadar yaktığı
	Keeping int // yalnızca kalede: tutuş, tepki, hız
}

const Neutral = 75

// Trait oyuncuya özgü yetenektir.
type Trait int

const (
	NoTrait    Trait = iota
	Rocket           // daha sert şut
	Dribbler         // topla koşarken yavaşlamaz
	Wall             // daha uzaktan top kapar
	Engine           // enerjisi daha yavaş biter
	Maestro          // sert ve şaşmaz pas
	Cat              // kalede erken tepki, uzun kol
	Cool             // çabuk gerilen, isabetli şut
	Wind             // daha hızlı depar
	TraitCount = iota
)

// Sheet bir oyuncunun maça getirdiği her şeydir.
type Sheet struct {
	Ratings Ratings
	Trait   Trait
}

// talent özelliklerin fizik ve yapay zekâdaki karşılığıdır. Hepsi çarpandır;
// reach piksel, stray radyandır.
type talent struct {
	speed, sprint, carry, drain float64
	shot, charge, aim, shotErr  float64
	pass, passErr               float64
	reach, recover              float64
	save, react, keeper         float64
}

func (s Sheet) talent() talent {
	// d nötrden uzaklıktır: -1 (0 puan) .. +0.32 (99 puan)
	d := func(v int) float64 { return float64(v-Neutral) / Neutral }
	miss := func(v int) float64 { return max(0, -d(v)) }
	r := s.Ratings
	t := talent{
		speed: 1 + 0.18*d(r.Pace), sprint: 1, carry: 0.9, drain: 1 - 0.9*d(r.Stamina),
		shot: 1 + 0.3*d(r.Shot), charge: 1, aim: max(0.3, 1-1.1*d(r.Shot)), shotErr: 0.25 * miss(r.Shot),
		pass: 1 + 0.2*d(r.Pass), passErr: 0.4 * miss(r.Pass),
		reach: 14 * d(r.Defence), recover: 1 - 0.7*d(r.Defence),
		save: 1 + 0.35*d(r.Keeping), react: 1 - 0.8*d(r.Keeping), keeper: 1 + 0.15*d(r.Keeping),
	}
	switch s.Trait {
	case Rocket:
		t.shot *= 1.15
	case Dribbler:
		t.carry = 1
	case Wall:
		t.reach += 7
	case Engine:
		t.drain *= 0.55
	case Maestro:
		t.pass, t.passErr = t.pass*1.15, 0
	case Cat:
		t.react, t.reach = t.react*0.6, t.reach+4
	case Cool:
		t.charge, t.aim, t.shotErr = 1.4, t.aim*0.5, 0
	case Wind:
		t.sprint = 1.07
	}
	return t
}

// Lineup bir takımın kadrosu ve dizilişidir. Sıra: kaleci, Shape.Spots sırası,
// sonra altıncı ve yedinci oyuncu ile yedekler. Daha az kişilik maçta SquadSlot'un seçtikleri oynar.
type Lineup struct {
	Shape  Shape
	Sheets [SquadSize]Sheet
}

// NeutralLineup herkesin eşit olduğu kadrodur.
func NeutralLineup() (l Lineup) {
	for i := range l.Sheets {
		l.Sheets[i].Ratings = Ratings{Neutral, Neutral, Neutral, Neutral, Neutral, Neutral}
	}
	return l
}

// SetLineup takımın kadrosunu kurar; ilk Step'ten önce çağrılmalıdır.
func (m *Match) SetLineup(t Team, l Lineup) {
	m.shapes[t], m.sheets[t] = l.Shape, l.Sheets
	for s := range m.Rules.Players {
		m.dress(m.index(t, s), SquadSlot(m.Rules.Players, s))
	}
	m.fillBench(t)
	m.setupKickoff(Home)
}
