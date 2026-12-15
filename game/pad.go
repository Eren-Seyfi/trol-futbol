package game

import (
	"fmt"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"futbol/sim"
)

const (
	noPad     = ebiten.GamepadID(-1)
	deadzone  = 0.22 // çubuğun merkezde titremesi yok sayılır
	menuTilt  = 0.6  // menüde seçim için gereken eğim
	padShoot  = ebiten.StandardGamepadButtonRightRight
	padShoot2 = ebiten.StandardGamepadButtonRightLeft
	padPass   = ebiten.StandardGamepadButtonRightBottom
	padStart  = ebiten.StandardGamepadButtonCenterRight
	padBack   = ebiten.StandardGamepadButtonCenterLeft
)

var padSprint = []ebiten.StandardGamepadButton{
	ebiten.StandardGamepadButtonFrontBottomRight, ebiten.StandardGamepadButtonFrontTopRight,
}

// pads bağlı kolları ve iki kişilik maçta hangisinin kime ait olduğunu tutar.
type pads struct {
	ids     []ebiten.GamepadID // düzeni tanınan bağlı kollar
	unknown int                // bağlı ama düzeni tanınmayan kol sayısı
	slots   [2]ebiten.GamepadID
	tilt    int // menüde çubuğun önceki yönü (-1, 0, 1)
	move    int // bu karedeki menü hareketi (-1 yukarı, 1 aşağı)
	lean    int // çubuğun önceki yatay yönü
	side    int // bu karedeki yatay menü hareketi (-1 sol, 1 sağ)
}

// update kolları tarar; maçta kullanılan bir kol koptuysa true döner.
func (p *pads) update(humans int) (lost bool) {
	p.ids, p.unknown = p.ids[:0], 0
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			p.ids = append(p.ids, id)
		} else {
			p.unknown++
		}
	}
	slices.Sort(p.ids)
	p.slots, lost = reassign(p.slots, p.ids, humans)

	tilt, lean := 0, 0
	for _, id := range p.ids {
		y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftTop) || y < -menuTilt {
			tilt = -1
		} else if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftBottom) || y > menuTilt {
			tilt = 1
		}
		x := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
		if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftLeft) || x < -menuTilt {
			lean = -1
		} else if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftRight) || x > menuTilt {
			lean = 1
		}
	}
	p.move, p.side = 0, 0
	if lean != p.lean {
		p.side = lean
	}
	p.lean = lean
	if tilt != p.tilt { // basılı tutmak seçimi bir kez kaydırır
		p.move = tilt
	}
	p.tilt = tilt
	return lost
}

// assign maç başında kolları dağıtır. Tek kol varsa 2. oyuncuya verilir:
// böylece 1. oyuncu klavyeyi tek başına kullanır.
func assign(ids []ebiten.GamepadID, humans int) [2]ebiten.GamepadID {
	s := [2]ebiten.GamepadID{noPad, noPad}
	switch {
	case humans < 2 && len(ids) > 0:
		s[0] = ids[0]
	case humans == 2 && len(ids) == 1:
		s[1] = ids[0]
	case humans == 2 && len(ids) > 1:
		s[0], s[1] = ids[0], ids[1]
	}
	return s
}

// reassign kopan kolun yerini boşaltır, yeni takılan kolu boş yere koyar.
// Takılı kalan kolun sahibi değişmez.
func reassign(s [2]ebiten.GamepadID, ids []ebiten.GamepadID, humans int) (_ [2]ebiten.GamepadID, lost bool) {
	for i := range s {
		if s[i] != noPad && !slices.Contains(ids, s[i]) {
			s[i], lost = noPad, true
		}
	}
	for _, id := range ids {
		if slices.Contains(s[:], id) {
			continue
		}
		for _, i := range []int{1, 0} { // önce 2. oyuncu
			if i < humans && s[i] == noPad {
				s[i] = id
				break
			}
		}
	}
	return s, lost
}

// pressed düğmeye herhangi bir kolda bu karede basıldı mı?
func (p *pads) pressed(buttons ...ebiten.StandardGamepadButton) bool {
	for _, id := range p.ids {
		for _, b := range buttons {
			if inpututil.IsStandardGamepadButtonJustPressed(id, b) {
				return true
			}
		}
	}
	return false
}

// read player numaralı oyuncunun kolunu okur; kolu yoksa boş girdi döner.
func (p *pads) read(player int) sim.Input {
	var in sim.Input
	id := p.slots[player]
	if id == noPad {
		return in
	}
	in.Move = stick(
		ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal),
		ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical),
	)
	down := func(b ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, b) }
	if down(ebiten.StandardGamepadButtonLeftLeft) {
		in.Move.X--
	}
	if down(ebiten.StandardGamepadButtonLeftRight) {
		in.Move.X++
	}
	if down(ebiten.StandardGamepadButtonLeftTop) {
		in.Move.Y--
	}
	if down(ebiten.StandardGamepadButtonLeftBottom) {
		in.Move.Y++
	}
	in.Sprint = slices.ContainsFunc(padSprint, down)
	in.Shoot = down(padShoot) || down(padShoot2)
	in.Pass = inpututil.IsStandardGamepadButtonJustPressed(id, padPass)
	in.Trick = inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightTop)
	in.Sub = inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonFrontTopLeft)
	return in
}

// stick ölü bölgeyi çıkarır ve kalan aralığı 0..1'e yayar.
func stick(x, y float64) sim.Vec {
	l := math.Hypot(x, y)
	if l < deadzone {
		return sim.Vec{}
	}
	k := min(1, (l-deadzone)/(0.95-deadzone)) / l
	return sim.Vec{X: x * k, Y: y * k}
}

// merge klavye ve kol girdisini birleştirir; ikisi de aynı anda çalışır.
func merge(a, b sim.Input) sim.Input {
	return sim.Input{
		Move:   a.Move.Add(b.Move).Limit(1),
		Sprint: a.Sprint || b.Sprint,
		Shoot:  a.Shoot || b.Shoot,
		Pass:   a.Pass || b.Pass,
		Trick:  a.Trick || b.Trick,
		Sub:    a.Sub || b.Sub,
	}
}

// status menüde gösterilen kol bilgisidir.
func (p *pads) status(twoPlayer bool) string {
	switch n := len(p.ids); {
	case n == 0 && p.unknown > 0:
		return "Oyun kolu bağlı ama düzeni tanınmadı"
	case n == 0:
		return "Oyun kolu bağlı değil"
	case !twoPlayer:
		return "Oyun kolu hazır"
	case n == 1:
		return "1 oyun kolu hazır: 2. oyuncuda"
	default:
		return fmt.Sprintf("%d oyun kolu hazır: ilk ikisi 1. ve 2. oyuncuda", n)
	}
}
