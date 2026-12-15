package sim

// Demo trol modundaki tek bir seçeneğin ne yaptığını gerçek kurallarla, küçük
// bir sahnede durmadan oynatır. Seçim ekranındaki tanıtım penceresi içindir.
type Demo struct {
	*Match
	Kind  ItemKind
	Focus Vec     // görüntünün ortası
	Width float64 // görüntüye sığan saha genişliği
	Loop  int     // kaçıncı tekrar

	age, end float64
	me, foe  int
	dribbled bool
}

const (
	demoThrow  = 0.3 // eşya havalanmadan önceki bekleme
	demoFlight = 1.0
	demoRest   = 1.3 // olay bitince başa sarmadan önceki süre
)

func NewDemo(kind ItemKind) *Demo {
	d := &Demo{Kind: kind}
	d.reset()
	return d
}

// reset sahneyi baştan kurar. İki takımda da birer kaleci ve birer oyuncu
// vardır; girdisi verilmeyen oyuncu yerinde durur.
func (d *Demo) reset() {
	m := NewMatch(Normal, 2, 2) // bu tohumla çalım da köpek de başarılı olur
	rules := Rules{Players: 2, Halves: 1, Seconds: 900, Crazy: true, Banned: AllPicks}
	if d.Kind == Tricks {
		rules.Banned &^= 1 << Tricks
	}
	m.SetRules(rules)
	m.Phase, m.ManualSwitch = Playing, true
	m.Ref.Pos, m.Ref.Down = Vec{PlayerR, FieldH - PlayerR}, 1e6 // hakem görüntüye girmesin
	d.Match, d.age, d.dribbled = m, 0, false
	d.me, d.foe = m.index(Home, 1), m.index(Away, 1)
	me, foe := &m.Players[d.me], &m.Players[d.foe]

	mid := Vec{FieldW / 2, FieldH / 2}
	d.Focus, d.Width, d.end = mid, 300, 5
	me.Pos, foe.Pos = mid.Add(Vec{-125, 0}), Vec{FieldW - 60, 60}
	switch d.Kind {
	case DogComes:
		d.Focus, d.Width, d.end = Vec{FieldW - 180, mid.Y}, 450, 7
		me.Pos = Vec{FieldW - 270, mid.Y}
		m.Runners[DogSlot] = Runner{Kind: StrayDog, Team: Home, Pos: Vec{FieldW - 440, mid.Y + 90}, life: 14}
	case CatComes:
		me.Pos = mid.Add(Vec{-110, 15})
		m.Runners[CatSlot] = Runner{Kind: StrayCat, Team: Away, Pos: mid.Add(Vec{60, -65}), life: 13}
	case FansInvade:
		d.Focus, d.Width, d.end = Vec{mid.X, 125}, 400, 4.2
		me.Pos, foe.Pos = Vec{mid.X - 20, 140}, Vec{mid.X + 100, 160}
		m.Runners[FanSlot] = Runner{Kind: Invader, Team: Away, Pos: Vec{mid.X - 170, 20}, life: 9}
		m.Runners[guardSlot] = Runner{Kind: Guard, Pos: Vec{mid.X + 290, 170}} // yakalama görüntünün içinde olsun
	case Tricks:
		me.Pos, foe.Pos = mid.Add(Vec{-60, 0}), mid.Add(Vec{0, 0})
		me.trickCD, d.end, d.Width = 0, 7, 360
		m.Owner, m.Ball = -1, Ball{Pos: mid.Add(Vec{-70, 55})}
		return
	default:
		stat := ItemStats[d.Kind]
		it := Item{Kind: d.Kind, From: mid.Add(Vec{120, -190}), To: mid, Age: -demoThrow, Flight: demoFlight}
		if stat.Slick {
			it.To = mid.Add(Vec{40, 0})
		}
		m.Items[0] = it
		d.end = demoThrow + demoFlight + stat.Down + demoRest
		if stat.Slick {
			d.end += 0.3
		}
	}
	m.take(d.me)
	m.Ball.Pos = me.Pos.Add(Vec{PlayerR + BallR + 3, 0})
}

// Step sahneyi bir kare oynatır; süresi dolunca başa sarar.
func (d *Demo) Step() {
	if d.age >= d.end || d.Phase == Kickoff { // gol sevinci bitti, santra gösterilmez
		d.Loop++
		d.reset()
	}
	d.age += DT
	me, foe := &d.Players[d.me], &d.Players[d.foe]
	var in [2]Input
	switch d.Kind {
	case DogComes, FansInvade: // yerinde durup olanı izler
	case CatComes:
		in[0].Move = Vec{0.35, 0}
	case Tricks:
		in[0] = d.tricks(me, foe)
	default:
		in[0].Move = Vec{0.7, 0}
		it, stat := &d.Items[0], ItemStats[d.Kind]
		if me.Hurt > 0 || me.safe > 0 && me.Down <= 0 {
			in[0].Move = Vec{0.3, 0}
		}
		if it.Kind == NoItem || stat.Slick || it.Landed() {
			break
		}
		// Gösterim hep isabet etsin: eşya oyuncunun olduğu yere iner.
		it.To = me.Pos
		if stat.Reach >= 1.4 { // geniş alan: yanındaki de düşer
			foe.Pos = me.Pos.Add(Vec{0, itemHit * stat.Reach * 0.9})
			foe.Vel, foe.Facing = me.Vel, me.Facing
		}
	}
	d.Match.Step(in)
}

// tricks önce rakibe tekme atar, sonra topu alıp çalımla yanından geçer.
func (d *Demo) tricks(me, foe *Player) (in Input) {
	switch {
	case d.dribbled:
		in.Move = Vec{0.8, 0}
	case d.age < 0.7:
	case d.age < 0.7+DT:
		in.Trick = true
	case d.Owner != d.me:
		in.Move = d.Ball.Pos.Sub(me.Pos).Norm().Mul(0.7)
	case foe.Down <= 0:
		to := foe.Pos.Sub(me.Pos)
		if in.Move = to.Norm().Mul(0.5); to.Len() < 75 {
			me.trickCD, in.Trick, d.dribbled = 0, true, true
			d.end = d.age + demoRest
		}
	}
	return in
}
