package game

import (
	"testing"

	"futbol/sim"
)

var phone = view{scale: 1.5, ox: 252} // Pixel 9: 2424x1080

func TestStickFloatsAndFollows(t *testing.T) {
	p := newTouch()
	p.feed([]finger{{id: 1, x: 200, y: 500}}, phone)
	if in := p.read(); !p.held || in.Move.Len() != 0 {
		t.Fatalf("ilk dokunuş hareket ettirmemeli: %+v", in)
	}
	p.feed([]finger{{id: 1, x: 200 + 3*stickR, y: 500}}, phone)
	if in := p.read(); in.Move.X < 0.99 || in.Move.Y != 0 {
		t.Errorf("sağa tam eğim beklenirdi: %v", in.Move)
	}
	// Merkez parmağı izlediği için az bir geri dönüş yönü çevirmeli.
	p.feed([]finger{{id: 1, x: 200 + 3*stickR - 1.5*stickR, y: 500}}, phone)
	if in := p.read(); in.Move.X >= 0 {
		t.Errorf("geri çekince sola dönmeliydi: %v", in.Move)
	}
	p.feed(nil, phone)
	if in := p.read(); in != (sim.Input{}) {
		t.Errorf("parmak kalkınca girdi kaldı: %+v", in)
	}
}

func TestStickAndButtonsTogether(t *testing.T) {
	p := newTouch()
	b := p.controls(phone)
	run := finger{id: 1, x: 200, y: 500}
	p.feed([]finger{run}, phone)
	run.x += stickR
	shoot, pass := finger{id: 2, x: b[touchShoot].x, y: b[touchShoot].y}, finger{id: 3, x: b[touchPass].x, y: b[touchPass].y}
	p.feed([]finger{run, shoot, pass}, phone)
	if in := p.read(); in.Move.X < 0.99 || !in.Shoot || !in.Pass || in.Sprint {
		t.Errorf("üç parmak birlikte: %+v", in)
	}
	p.feed([]finger{run, shoot, pass}, phone)
	if in := p.read(); !in.Shoot || in.Pass {
		t.Errorf("şut sürmeli, pas tekrarlanmamalı: %+v", in)
	}
}

func TestTapOpensMenuAndPausesMatch(t *testing.T) {
	g := newGame()
	g.view, g.touch.active = phone, true
	row := menuButtons(ui{true, 1})[choiceMatch]
	tap := func(x, y float64) {
		g.touch.feed([]finger{{id: 7, x: x, y: y}}, phone)
		g.mouse = mouse{}
		g.mouse.follow(&g.touch)
	}
	tap(row.x+9, row.y+9)
	if g.updateMenu(); g.screen != setupScreen {
		t.Fatal("menüye dokunmak maç ayarlarını açmadı")
	}
	g.touch.feed(nil, phone)
	start := g.setupButtons()[setupStart]
	tap(start.x+9, start.y+9)
	if g.updateSetup(); g.screen != matchScreen {
		t.Fatal("başla düğmesi maçı açmadı")
	}
	g.touch.feed(nil, phone)
	p := g.touch.controls(phone)[touchPause]
	tap(p.x, p.y)
	if g.updateMatch(false); !g.paused {
		t.Error("duraklat düğmesi çalışmadı")
	}
}

// Düğmeler her ekran oranında görünür kalmalı ve birbirine değmemeli.
func TestTouchButtonsFitEveryScreen(t *testing.T) {
	for _, size := range [][2]float64{{2424, 1080}, {1280, 720}, {2048, 1536}} {
		s := min(size[0]/designW, size[1]/designH)
		v := view{s, (size[0] - designW*s) / 2, (size[1] - designH*s) / 2}
		for _, p := range []touch{{size: 0.5}, {size: 1}, {size: 1.5}, {size: 1.5, mirror: true}} {
			p.tricks = true
			list := p.controls(v)
			for i, b := range list {
				x, y, r := v.ox+b.x*s, v.oy+b.y*s, b.r*s
				if x-r < 0 || y-r < 0 || x+r > size[0] || y+r > size[1] {
					t.Errorf("%v %+v: %d. düğme ekrandan taşıyor", size, p, i)
				}
				if home := list[touchStick].x; i != touchStick && (onStick(home, b.x-b.r) || onStick(home, b.x+b.r)) {
					t.Errorf("%v %+v: %d. düğme çubuğun alanında", size, p, i)
				}
				for _, o := range list[:i] {
					if d := (sim.Vec{X: b.x - o.x, Y: b.y - o.y}).Len(); d < b.r+o.r {
						t.Errorf("%v %+v: düğmeler üst üste", size, p)
					}
				}
			}
		}
	}
}

func TestSuspendPausesOnlyMatch(t *testing.T) {
	defer suspended.Store(false)
	g := newGame()
	g.startMatch()
	Suspend()
	if g.updateMatch(false); !g.paused {
		t.Error("arka plana geçince maç duraklamadı")
	}
}
