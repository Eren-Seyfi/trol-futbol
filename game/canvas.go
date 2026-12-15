package game

import (
	"bytes"
	"image/color"
	"log"
	"math"
	"strconv"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"

	"futbol/sim"
)

// Her şey 1280x720'lik tasarım alanına göre konumlanır; view bunu gerçek
// ekran piksellerine çevirir. Böylece her çözünürlükte keskin görünür.
const (
	designW = 1280
	designH = 720
)

// Width ve Height masaüstü penceresinin ilk boyutudur.
const (
	Width  = designW
	Height = designH
)

type view struct{ scale, ox, oy float64 }

func (g *Game) Layout(w, h int) (int, int) {
	fw, fh := g.LayoutF(float64(w), float64(h))
	return int(fw), int(fh)
}

func (g *Game) LayoutF(w, h float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	w, h = max(1, w*s), max(1, h*s)
	g.view = fit(w, h)
	return w, h
}

// fit tasarım alanını w x h piksellik ekrana ortalayarak sığdırır.
func fit(w, h float64) view {
	s := min(w/designW, h/designH)
	return view{s, (w - designW*s) / 2, (h - designH*s) / 2}
}

var fontSource = func() *text.GoTextFaceSource {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		log.Fatal(err)
	}
	return s
}()

// canvas tasarım koordinatlarıyla çizim yapar.
type canvas struct {
	img *ebiten.Image
	view
}

func (c canvas) xy(x, y float64) (float32, float32) {
	return float32(c.ox + x*c.scale), float32(c.oy + y*c.scale)
}

func (c canvas) rect(x, y, w, h float64, clr color.Color) {
	px, py := c.xy(x, y)
	// Ebitengine kenarı yumuşatılan çok geniş şekillerin sağını kırpar; bütün
	// ekranı kaplayan bir dikdörtgenin yumuşak kenara zaten ihtiyacı yoktur.
	smooth := w*c.scale < 2000
	vector.FillRect(c.img, px, py, float32(w*c.scale), float32(h*c.scale), clr, smooth)
}

func (c canvas) frame(x, y, w, h, lw float64, clr color.Color) {
	px, py := c.xy(x, y)
	vector.StrokeRect(c.img, px, py, float32(w*c.scale), float32(h*c.scale), float32(lw*c.scale), clr, true)
}

// Maçta her karede yüzden çok daire ve çizgi çizilir. vector bunları her
// seferinde yeniden hesaplar; bu, tarayıcıda ve telefonda çok yavaştır. Onun
// yerine hazır beyaz resimler boyutlandırılıp boyanır.

func (c canvas) circle(x, y, r float64, clr color.Color) {
	px, py := c.xy(x, y)
	k := r * c.scale / discR
	if k > 1 {
		vector.FillCircle(c.img, px, py, float32(r*c.scale), clr, true)
		return
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-discR-1, -discR-1)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(float64(px), float64(py))
	op.ColorScale.ScaleWithColor(clr)
	src := bigDisc()
	if k < discSmall/discR { // küçüklerde mipmap gerekmesin diye ayrı resim
		op.GeoM.Reset()
		op.GeoM.Translate(-discSmall-1, -discSmall-1)
		op.GeoM.Scale(r*c.scale/discSmall, r*c.scale/discSmall)
		op.GeoM.Translate(float64(px), float64(py))
		src = smallDisc()
	}
	c.img.DrawImage(src, op)
}

const discR, discSmall = 255, 31

var bigDisc, smallDisc = sync.OnceValue(func() *ebiten.Image { return newDisc(discR) }),
	sync.OnceValue(func() *ebiten.Image { return newDisc(discSmall) })

func newDisc(r int) *ebiten.Image {
	img := ebiten.NewImage(2*r+2, 2*r+2)
	vector.FillCircle(img, float32(r+1), float32(r+1), float32(r), white, true)
	return img
}

// layer seyrek değişen bir çizimi saklar: yalnızca pencere boyutu değişince
// yeniden çizilir.
type layer struct {
	img *ebiten.Image
	view
}

func (l *layer) draw(c canvas, paint func(canvas)) {
	if size := c.img.Bounds().Size(); l.img == nil || l.view != c.view || l.img.Bounds().Size() != size {
		if l.img != nil {
			l.img.Deallocate()
		}
		l.img, l.view = ebiten.NewImage(size.X, size.Y), c.view
		paint(canvas{l.img, c.view})
	}
	c.img.DrawImage(l.img, nil)
}

func (c canvas) ring(x, y, r, lw float64, clr color.Color) {
	px, py := c.xy(x, y)
	key := ringSize{float32(r * c.scale), float32(lw * c.scale)}
	mid := float32(math.Ceil(float64(key.r+key.lw/2))) + 1
	img := rings[key]
	if img == nil {
		if len(rings) >= 32 { // pencere boyutu değiştikçe eskiler birikmesin
			for k, old := range rings {
				old.Deallocate()
				delete(rings, k)
			}
		}
		img = ebiten.NewImage(int(2*mid), int(2*mid))
		vector.StrokeCircle(img, mid, mid, key.r, key.lw, white, true)
		rings[key] = img
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(float64(px-mid), float64(py-mid))
	op.ColorScale.ScaleWithColor(clr)
	c.img.DrawImage(img, op)
}

// ringSize halkanın ekran pikseliyle yarıçapı ve kalınlığıdır.
type ringSize struct{ r, lw float32 }

var rings = map[ringSize]*ebiten.Image{}

func (c canvas) line(x0, y0, x1, y1, lw float64, clr color.Color) {
	ax, ay := c.xy(x0, y0)
	dx, dy := (x1-x0)*c.scale, (y1-y0)*c.scale
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-1, -stripW/2-1) // çevresindeki boş piksel kenarı yumuşatır
	op.GeoM.Scale(math.Hypot(dx, dy)/stripW, lw*c.scale/stripW)
	op.GeoM.Rotate(math.Atan2(dy, dx))
	op.GeoM.Translate(float64(ax), float64(ay))
	op.ColorScale.ScaleWithColor(clr)
	c.img.DrawImage(strip(), op)
}

const stripW = 16

var strip = sync.OnceValue(func() *ebiten.Image {
	img := ebiten.NewImage(stripW+2, stripW+2)
	vector.FillRect(img, 1, 1, stripW, stripW, white, false)
	return img
})

// capsule uçları yuvarlak kalın çizgidir.
func (c canvas) capsule(x0, y0, x1, y1, lw float64, clr color.Color) {
	c.line(x0, y0, x1, y1, lw, clr)
	c.circle(x0, y0, lw/2, clr)
	c.circle(x1, y1, lw/2, clr)
}

// text yazıyı (x, y) dikey ortasına göre çizer.
func (c canvas) text(s string, x, y, size float64, align text.Align, clr color.Color) {
	op := &text.DrawOptions{}
	px, py := c.xy(x, y)
	op.GeoM.Translate(float64(px), float64(py))
	op.ColorScale.ScaleWithColor(clr)
	op.LineSpacing = size * 1.4 * c.scale
	op.PrimaryAlign, op.SecondaryAlign = align, text.AlignCenter
	text.Draw(c.img, s, &text.GoTextFace{Source: fontSource, Size: size * c.scale}, op)
}

// textWidth yazının tasarım birimindeki genişliğidir.
func textWidth(s string, size float64) float64 {
	return text.Advance(s, &text.GoTextFace{Source: fontSource, Size: size})
}

// dim kenar boşlukları dahil bütün ekranı karartır.
func (c canvas) dim() {
	c.rect(-c.ox/c.scale, -c.oy/c.scale, designW+2*c.ox/c.scale, designH+2*c.oy/c.scale, dim)
}

func itoa(v int) string { return strconv.Itoa(v) }

// pitch sahayı tribüne yer açacak kadar küçülten tuvaldir: içinde saha
// koordinatları (fieldX, fieldY) her zamanki gibi kullanılır.
func (c canvas) pitch() canvas {
	const cx, cy = designW / 2, fieldY + sim.FieldH/2
	c.ox += (cx - cx*pitchScale) * c.scale
	c.oy += (pitchMid - cy*pitchScale) * c.scale
	c.scale *= pitchScale
	return c
}

const (
	pitchScale = 0.88
	pitchMid   = 404 // küçültülmüş sahanın orta yüksekliği; üstünde tribün var
)
