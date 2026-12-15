package sim

import (
	"encoding/binary"
	"errors"
	"math"
)

// Online maçta Step yalnızca maçı yöneten bilgisayarda çağrılır; öbürleri
// her adımın sonucunu bu görüntüden (snapshot) okuyup ekrana çizer.

const (
	playerFloats = 12
	ballFloats   = 4 + 2 + 2 // top, saat, şut gücü
	refFloats    = 11
	matchFloats  = ballFloats + refFloats + 2*BenchSize
	matchBytes   = 8
	eventSize    = 2
	maxEvents    = 32

	// Yalnızca trol modunda gönderilenler.
	itemFloats   = 7
	runnerFloats = 7
	crazeFloats  = 2 + maxItems*itemFloats + MaxRunners*runnerFloats
	crazyPlayer  = 2 // yerde kalma ve sakatlık süresi
)

// snapshotSize olaysız görüntünün uzunluğudur; oyuncu sayısına bağlıdır.
func (m *Match) snapshotSize() int {
	return matchBytes + 4*m.snapshotFloats()
}

func (m *Match) snapshotFloats() int {
	n := matchFloats + len(m.Players)*playerFloats
	if m.Rules.Crazy {
		n += len(m.Players)*crazyPlayer + crazeFloats
	}
	return n
}

var errSnapshot = errors.New("maç görüntüsü bozuk")

// AppendState maçın çizim ve ses için gereken durumunu b'ye ekler.
func (m *Match) AppendState(b []byte) []byte {
	events := m.Events[:min(len(m.Events), maxEvents)]
	b = append(b, byte(m.Phase), byte(m.Half), byte(m.LastScorer), byte(m.Owner+1),
		byte(m.Controlled[0]+1), byte(m.Controlled[1]+1), byte(min(m.Score[0], 255)), byte(min(m.Score[1], 255)))
	put := func(list ...float64) {
		for _, v := range list {
			b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(v)))
		}
	}
	put(m.Ball.Pos.X, m.Ball.Pos.Y, m.Ball.Vel.X, m.Ball.Vel.Y, m.Clock, m.HalfLength, m.Charge[0], m.Charge[1])
	r := &m.Ref
	put(r.Pos.X, r.Pos.Y, r.Vel.X, r.Vel.Y, r.Look.X, r.Look.Y, r.Busy, r.Down, r.Show, float64(r.Card), float64(r.On))
	for t := range m.Bench {
		for _, r := range m.Bench[t] {
			v := float64(r.Who) // çıkan oyuncular eksiyle gösterilir
			if r.Used {
				v = -1 - v
			}
			put(v)
		}
	}
	for i := range m.Players {
		p := &m.Players[i]
		put(p.Pos.X, p.Pos.Y, p.Vel.X, p.Vel.Y, p.Facing.X, p.Facing.Y, p.Stamina, p.Stun, p.Lunge, float64(p.Who), float64(p.Out), float64(p.Yellow))
	}
	if m.Rules.Crazy {
		for i := range m.Players {
			put(m.Players[i].Down, m.Players[i].Hurt)
		}
		put(m.Mood[0], m.Mood[1])
		for _, it := range m.Items {
			put(float64(it.Kind), it.From.X, it.From.Y, it.To.X, it.To.Y, it.Age, it.Flight)
		}
		for _, r := range m.Runners {
			caught := 0.0
			if r.Caught {
				caught = 1
			}
			put(float64(r.Kind), float64(r.Team), r.Pos.X, r.Pos.Y, r.Vel.X, r.Vel.Y, caught)
		}
	}
	for _, e := range events {
		b = append(b, byte(e.Kind), byte(e.Power*255))
	}
	return b
}

// LoadState AppendState'in yazdığını maça uygular. Veri ağdan gelir: bozuksa
// maça dokunmadan hata döner. İki tarafta da aynı Rules kurulu olmalıdır.
func (m *Match) LoadState(b []byte) error {
	size := m.snapshotSize()
	if len(b) < size || (len(b)-size)%eventSize != 0 || len(b) > size+maxEvents*eventSize {
		return errSnapshot
	}
	phase, half, scorer := Phase(b[0]), int(b[1]), Team(b[2])
	owner, control := int(b[3])-1, [2]int{int(b[4]) - 1, int(b[5]) - 1}
	if phase >= phaseCount || half < 1 || half > m.Rules.Halves || scorer > Away || max(owner, control[0], control[1]) >= len(m.Players) {
		return errSnapshot
	}
	var f [matchFloats + 2*MaxTeam*(playerFloats+crazyPlayer) + crazeFloats]float64
	for i := range m.snapshotFloats() {
		f[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(b[matchBytes+4*i:])))
		if !(math.Abs(f[i]) < 1e5) { // NaN burada yakalanır
			return errSnapshot
		}
	}
	tail := b[size:]
	for i := 0; i < len(tail); i += eventSize {
		if EventKind(tail[i]) >= EventKinds {
			return errSnapshot
		}
	}
	ref, bench, ok := m.readSide(f[ballFloats:matchFloats])
	if !ok {
		return errSnapshot
	}
	for i := range m.Players {
		v := f[matchFloats+i*playerFloats:]
		if whole(v[9], SquadSize) < 0 || whole(v[10], int(presences)) < 0 || whole(v[11], 3) < 0 {
			return errSnapshot
		}
	}
	downs := f[matchFloats+len(m.Players)*playerFloats:]
	craze, ok := readCraze(downs[len(m.Players)*crazyPlayer:])
	if m.Rules.Crazy && !ok {
		return errSnapshot
	}

	m.Phase, m.Half, m.LastScorer, m.Owner, m.Controlled = phase, half, scorer, owner, control
	m.Score = [2]int{int(b[6]), int(b[7])}
	m.Ball.Pos, m.Ball.Vel = Vec{f[0], f[1]}, Vec{f[2], f[3]}
	m.Clock, m.HalfLength, m.Charge = f[4], f[5], [2]float64{f[6], f[7]}
	for i := range m.Players {
		p, v := &m.Players[i], f[matchFloats+i*playerFloats:]
		p.Pos, p.Vel, p.Facing = Vec{v[0], v[1]}, Vec{v[2], v[3]}, Vec{v[4], v[5]}
		p.Stamina, p.Stun, p.Lunge = v[6], v[7], v[8]
		p.Who, p.Out, p.Yellow = int(v[9]), Presence(v[10]), int(v[11])
	}
	m.Ref, m.Bench = ref, bench
	if m.Rules.Crazy {
		m.Mood, m.Items, m.Runners = craze.Mood, craze.Items, craze.Runners
		for i := range m.Players {
			m.Players[i].Down, m.Players[i].Hurt = downs[2*i], downs[2*i+1]
		}
	}
	m.Events = m.Events[:0]
	for i := 0; i < len(tail); i += eventSize {
		m.Events = append(m.Events, Event{EventKind(tail[i]), float64(tail[i+1]) / 255})
	}
	return nil
}

// whole 0..n-1 arasında tam sayı olmayan değer için -1 döner.
func whole(v float64, n int) int {
	if i := int(v); float64(i) == v && i >= 0 && i < n {
		return i
	}
	return -1
}

// readSide hakemi ve kulübeleri çözer.
func (m *Match) readSide(f []float64) (r Referee, bench [2][BenchSize]Reserve, ok bool) {
	card, on := whole(f[9], int(cardCount)), whole(f[10], len(m.Players))
	if card < 0 || on < 0 {
		return r, bench, false
	}
	r = Referee{Pos: Vec{f[0], f[1]}, Vel: Vec{f[2], f[3]}, Look: Vec{f[4], f[5]}, Busy: f[6], Down: f[7], Show: f[8], Card: Card(card), On: on}
	for i, v := range f[refFloats:] {
		used := v < 0
		if used {
			v = -1 - v
		}
		who := whole(v, SquadSize)
		if who < 0 {
			return r, bench, false
		}
		bench[i/BenchSize][i%BenchSize] = Reserve{who, used}
	}
	return r, bench, true
}

// readCraze trol modunun görüntüsünü çözer; tanınmayan türde false döner.
func readCraze(f []float64) (c Craze, ok bool) {
	kind := whole
	c.Mood = [2]float64{f[0], f[1]}
	f = f[2:]
	for i := range c.Items {
		k := kind(f[0], int(ItemKinds))
		if k < 0 {
			return c, false
		}
		c.Items[i] = Item{ItemKind(k), Vec{f[1], f[2]}, Vec{f[3], f[4]}, f[5], f[6]}
		f = f[itemFloats:]
	}
	for i := range c.Runners {
		k, t := kind(f[0], int(runnerKinds)), kind(f[1], 2)
		if k < 0 || t < 0 {
			return c, false
		}
		c.Runners[i] = Runner{Kind: RunnerKind(k), Team: Team(t), Pos: Vec{f[2], f[3]}, Vel: Vec{f[4], f[5]}, Caught: f[6] > 0}
		f = f[runnerFloats:]
	}
	return c, true
}
