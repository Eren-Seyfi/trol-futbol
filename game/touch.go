package game

import (
	"math"
	"runtime"
	"strings"
	"sync/atomic"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/sim"
)

const stickR = 85 // sanal çubuğun yarıçapı

// Dokunmatik düğmeler.
const (
	touchShoot = iota
	touchPass
	touchSprint
	touchPause
	touchTrick // yalnızca trol modunda
	touchCount
	touchStick   = touchCount // yerleşimde çubuk son sıradadır
	controlCount = touchCount + 1
)

// finger ekrana değen bir parmaktır; konumu tasarım koordinatındadır.
type finger struct {
	id     ebiten.TouchID
	x, y   float64
	button bool // bir düğmenin üstünde başladı; kalkana kadar çubuğu oynatmaz
}

type round struct{ x, y, r float64 }

// spot oyuncunun bir kontrole verdiği yerdir: görünen ekranın oranı (0..1).
// Sıfır değeri varsayılan yer demektir.
type spot struct{ X, Y float64 }

// touch dokunmatik kontrollerin durumudur.
type touch struct {
	size    float64 // düğme boyutu çarpanı
	mirror  bool    // çubuk sağda, düğmeler solda
	spots   [controlCount]spot
	active  bool // kontroller ekranda mı: son kullanılan girdi dokunmatikse
	fingers []finger
	tap     *finger  // bu karede ekrana yeni değen parmak
	keep    []button // çubuğu başlatmaması gereken düğmeler
	tricks  bool     // hile düğmesi ekranda mı
	down    [touchCount]bool
	fresh   [touchCount]bool // bu karede basılanlar

	// Yüzen çubuk: merkezi parmağın ilk değdiği yerdir.
	held  bool
	id    ebiten.TouchID
	base  sim.Vec
	thumb sim.Vec
}

func newTouch() touch {
	return touch{size: 1, active: runtime.GOOS == "android" || runtime.GOOS == "ios"}
}

func (t *touch) update(v view) {
	var now []finger
	for _, id := range ebiten.AppendTouchIDs(nil) {
		x, y := ebiten.TouchPositionF(id)
		now = append(now, finger{id: id, x: (x - v.ox) / v.scale, y: (y - v.oy) / v.scale})
	}
	t.feed(now, v)
}

// feed bu karedeki parmakları işler.
func (t *touch) feed(now []finger, v view) {
	list, r := t.controls(v), t.radius()
	// Düğme, üstünde parmak olduğu sürece basılıdır: parmağı kaldırmadan
	// birinden ötekine kaydırmak da işe yarar.
	before := t.down
	t.down, t.tap = [touchCount]bool{}, nil
	for i := range now {
		f := &now[i]
		old := find(t.fingers, f.id)
		if old == nil {
			t.tap = f
			f.button = mouse{x: f.x, y: f.y}.over(t.keep) >= 0
		} else {
			f.button = old.button
		}
		if t.held && f.id == t.id {
			continue
		}
		if b := hitButton(list, f.x, f.y); b >= 0 {
			t.down[b] = true
			f.button = f.button || old == nil
		}
	}
	t.fingers = now
	t.active = t.active || len(now) > 0
	for i := range t.down {
		t.fresh[i] = t.down[i] && !before[i]
	}

	if t.held && find(now, t.id) == nil {
		t.held = false
	}
	for _, f := range now {
		p := sim.Vec{X: f.x, Y: f.y}
		if !t.held && !f.button && onStick(list[touchStick].x, f.x) {
			t.held, t.id, t.base = true, f.id, p
		}
		if !t.held || f.id != t.id {
			continue
		}
		// Parmak çemberin dışına taşarsa merkez peşinden gelir; böylece
		// yön değiştirmek için uzun yol gerekmez.
		d := p.Sub(t.base)
		if l := d.Len(); l > r {
			t.base = t.base.Add(d.Mul(1 - r/l))
		}
		t.thumb = p
	}
}

// hitButton noktanın altındaki düğmeyi bulur, yoksa -1. Küçük ıskalamalar
// sayılır; düğmeler üst üsteyse merkezi yakın olan kazanır.
func hitButton(list [controlCount]round, x, y float64) int {
	best, near := -1, 1.15
	for i, b := range list[:touchCount] {
		if b.r == 0 {
			continue
		}
		if d := math.Hypot(x-b.x, y-b.y) / b.r; d <= near {
			best, near = i, d
		}
	}
	return best
}

// onStick x'in, çubuğun durduğu yarıda olduğunu bildirir: çubuk o yarıda
// parmağın değdiği yerde açılır.
func onStick(home, x float64) bool {
	if home > designW/2 {
		x = designW - x
	}
	return x < designW*0.45
}

func find(list []finger, id ebiten.TouchID) *finger {
	for i := range list {
		if list[i].id == id {
			return &list[i]
		}
	}
	return nil
}

// read dokunmatik girdiyi oyunun girdisine çevirir.
func (t *touch) read() sim.Input {
	in := sim.Input{Shoot: t.down[touchShoot], Pass: t.fresh[touchPass], Trick: t.fresh[touchTrick], Sprint: t.down[touchSprint]}
	if t.held {
		d := t.thumb.Sub(t.base).Mul(1 / t.radius())
		in.Move = stick(d.X, d.Y)
	}
	return in
}

// controls düğmelerin ve çubuğun yerlerini verir. Varsayılan yerler ekranın
// gerçek kenarlarına yaslanır: geniş telefonlarda sahanın yanındaki boşluğa,
// başparmağın altına düşerler.
func (t *touch) controls(v view) [controlCount]round {
	k, s := t.size, v.visible()
	list := [controlCount]round{ // x sağ kenara, y alt kenara uzaklık
		touchShoot:  {100 * k, 125 * k, 66 * k},
		touchPass:   {245 * k, 90 * k, 54 * k},
		touchSprint: {100 * k, 265 * k, 54 * k},
		touchTrick:  {235 * k, 218 * k, 50 * k},
		touchPause:  {42, s.h - 42, 30},
		touchStick:  {s.w - 120*k, 135 * k, t.radius()},
	}
	for i := range list {
		b := &list[i]
		b.x, b.y = s.x+s.w-b.x, s.y+s.h-b.y
		if t.mirror {
			b.x = designW - b.x
		}
		if p := t.spots[i]; p != (spot{}) {
			b.x, b.y = s.x+p.X*s.w, s.y+p.Y*s.h
		}
		// Ekran küçülse de düğme büyüse de hiçbiri dışarıda kalmasın.
		b.x = min(s.x+s.w-b.r, max(s.x+b.r, b.x))
		b.y = min(s.y+s.h-b.r, max(s.y+b.r, b.y))
	}
	if !t.tricks { // yarıçapı sıfır olan düğme ne çizilir ne basılır
		list[touchTrick].r = 0
	}
	return list
}

// visible kenar boşlukları dahil görünen alandır (tasarım koordinatında).
func (v view) visible() button {
	return button{x: -v.ox / v.scale, y: -v.oy / v.scale, w: designW + 2*v.ox/v.scale, h: designH + 2*v.oy/v.scale}
}

func (t *touch) radius() float64 { return stickR * t.size }

// Düğmelerin üstündeki işaretler.
var (
	signShoot  = sign{iconShoot, "ŞUT"}
	signPass   = sign{iconPass, "PAS"}
	signSprint = sign{iconSprint, "DEPAR"}
	signPause  = sign{iconPause, ""}
	signTrick  = sign{iconBoots, "ÇALIM"}
)

func (g *Game) drawTouch(c canvas) {
	if !g.touch.active || g.paused || g.match.Phase == sim.FullTime {
		return
	}
	signs := [touchCount]sign{{iconSteal, "KAP"}, {iconSwap, "DEĞİŞ"}, signSprint, signPause, {iconBomb, "TEKME"}}
	if o := g.match.Owner; o >= 0 && o == g.match.Controlled[g.you()] {
		signs[touchShoot], signs[touchPass], signs[touchTrick] = signShoot, signPass, signTrick
	}
	g.drawControls(c, signs)
}

// drawControls düğmeleri ve çubuğu çizer; ayar ekranı da önizleme için kullanır.
func (g *Game) drawControls(c canvas, signs [touchCount]sign) {
	t := &g.touch
	faint, edge := touchBack, touchEdge
	faint.A = uint8(min(255, float64(faint.A)*touchAlphas[g.set.Alpha]))
	edge.A = uint8(min(255, float64(edge.A)*touchAlphas[g.set.Alpha]))
	list := t.controls(g.view)
	for i, b := range list[:touchCount] {
		if b.r == 0 {
			continue
		}
		back, clr := faint, white
		if t.down[i] {
			back, clr = gold, ink
		}
		c.circle(b.x, b.y, b.r, back)
		c.ring(b.x, b.y, b.r, 3, edge)
		if signs[i].label == "" {
			c.icon(signs[i].icon, b.x, b.y, b.r, clr)
			continue
		}
		c.icon(signs[i].icon, b.x, b.y-b.r*0.2, b.r*0.75, clr)
		c.text(signs[i].label, b.x, b.y+b.r*0.46, b.r*0.28, text.AlignCenter, clr)
	}
	// Parmak yokken çubuğun yeri soluk durur ki nereden sürükleneceği belli olsun.
	r := t.radius()
	base := sim.Vec{X: list[touchStick].x, Y: list[touchStick].y}
	thumb := base
	if t.held && g.screen == matchScreen {
		base, thumb = t.base, t.thumb
	}
	c.circle(base.X, base.Y, r, faint)
	c.ring(base.X, base.Y, r, 3, edge)
	c.circle(thumb.X, thumb.Y, 36*t.size, edge)
}

// plain dokunmatikte anlamsız olan tuş adını düğme yazısından atar.
func (g *Game) plain(label string) string {
	if g.touch.active {
		label, _, _ = strings.Cut(label, " (")
	}
	return label
}

var backPressed, suspended atomic.Bool

// Suspend uygulamanın arka plana geçtiğini bildirir; maç dönüşte duraklatılmış
// olur. Back gibi başka bir iş parçacığından çağrılabilir.
func Suspend() { suspended.Store(true) }

// Back Android'in geri hareketini bildirir; Esc tuşu gibi davranır.
// Başka bir iş parçacığından çağrılabilir.
func Back() { backPressed.Store(true) }
