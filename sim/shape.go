package sim

// Shape takımın dizilişidir (kaleci hariç dört oyuncu).
type Shape int

const (
	Diamond    Shape = iota // 1-2-1
	Square                  // 2-2
	Defensive               // 2-1-1
	Attacking               // 1-1-2
	ShapeCount = iota
)

// shapes saha oranlarıyla dizilişlerdir (sağa hücum eden takım için). İlk
// oyuncu kalecidir, sonuncusu santrayı yapan forvet. Yerler benzetimle
// ayarlandı: simetrik iki defans ortayı boş bırakıp çok gol yiyordu.
var shapes = [ShapeCount][TeamSize]Vec{
	Diamond:   {{0.03, 0.50}, {0.24, 0.50}, {0.44, 0.20}, {0.44, 0.80}, {0.62, 0.50}},
	Square:    {{0.03, 0.50}, {0.20, 0.46}, {0.32, 0.54}, {0.52, 0.25}, {0.60, 0.70}},
	Defensive: {{0.03, 0.50}, {0.20, 0.48}, {0.30, 0.30}, {0.36, 0.70}, {0.62, 0.50}},
	Attacking: {{0.03, 0.50}, {0.23, 0.50}, {0.42, 0.50}, {0.60, 0.26}, {0.60, 0.74}},
}

// Spots oyuncuların yerleridir, saha oranı olarak (sağa hücum ederken).
func (s Shape) Spots() [TeamSize]Vec { return shapes[s] }

// Beş kişi dışındaki takımların yerleri. Az kişiyle diziliş yalnızca takımı
// öne ya da geriye kaydırır; kalabalık takımda beşliye iki yer eklenir.
var (
	smallSpots = [TeamSize][]Vec{
		2: {{0.03, 0.50}, {0.40, 0.50}},
		3: {{0.03, 0.50}, {0.24, 0.46}, {0.54, 0.56}},
		4: {{0.03, 0.50}, {0.22, 0.50}, {0.42, 0.27}, {0.57, 0.68}},
	}
	smallShift = [ShapeCount]float64{Defensive: -0.04, Attacking: 0.05}

	extraSpots = [ShapeCount][MaxTeam - TeamSize]Vec{
		Diamond:   {{0.34, 0.64}, {0.34, 0.36}},
		Square:    {{0.38, 0.80}, {0.38, 0.20}},
		Defensive: {{0.46, 0.50}, {0.26, 0.76}},
		Attacking: {{0.34, 0.72}, {0.34, 0.28}},
	}
)

// spot oyuncunun dizilişteki yeridir.
func (m *Match) spot(t Team, slot int) Vec {
	shape := m.shapes[t]
	switch n := m.Rules.Players; {
	case n < TeamSize:
		v := smallSpots[n][slot]
		if slot > 0 {
			v.X += smallShift[shape]
		}
		return v
	case slot >= TeamSize:
		return extraSpots[shape][slot-TeamSize]
	}
	return shapes[shape][slot]
}
