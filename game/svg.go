package game

import (
	"encoding/xml"
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"

	"futbol/sim"
)

// Lucide ikonları 24x24'lük alanda, 2 birim kalınlıkta, uçları yuvarlak
// çizgilerden oluşur. Bu yüzden genel bir SVG kütüphanesi gerekmez: şekiller
// kısa doğru parçalarına bölünür, her pikselin en yakın parçaya uzaklığı
// çizginin içinde mi dışında mı olduğunu söyler.
const (
	svgSize   = 24.0
	svgStroke = 2.0
	svgSteps  = 12 // bir eğri kaç parçaya bölünür
)

type segment struct{ a, b sim.Vec }

// tracer ikonun çizgilerini toplar.
type tracer struct {
	list       []segment
	at, start  sim.Vec
	prev       sim.Vec // önceki eğrinin ikinci denetim noktası (S komutu için)
	afterCurve bool
}

func (t *tracer) line(p sim.Vec) { t.list, t.at = append(t.list, segment{t.at, p}), p }

func (t *tracer) cubic(c1, c2, p sim.Vec) {
	a := t.at
	for i := 1; i <= svgSteps; i++ {
		k := float64(i) / svgSteps
		n := 1 - k
		t.line(a.Mul(n * n * n).Add(c1.Mul(3 * n * n * k)).Add(c2.Mul(3 * n * k * k)).Add(p.Mul(k * k * k)))
	}
	t.prev, t.afterCurve = c2, true
}

// arc SVG belirtimindeki "uç noktadan merkeze" dönüşümüdür (ek B.2.4).
func (t *tracer) arc(rx, ry, tilt float64, large, sweep bool, p sim.Vec) {
	if rx == 0 || ry == 0 || p == t.at {
		t.line(p)
		return
	}
	sin, cos := math.Sincos(tilt * math.Pi / 180)
	h := t.at.Sub(p).Mul(0.5)
	u := sim.Vec{X: (cos*h.X + sin*h.Y) / rx, Y: (cos*h.Y - sin*h.X) / ry}
	if l := u.Len(); l > 1 { // yarıçap iki noktaya yetmiyorsa büyütülür
		rx, ry, u = rx*l, ry*l, u.Mul(1/l)
	}
	k := math.Sqrt(max(0, 1/u.Dot(u)-1))
	if large == sweep {
		k = -k
	}
	center := sim.Vec{X: k * u.Y, Y: -k * u.X}
	from, to := u.Sub(center), u.Mul(-1).Sub(center)
	a0 := math.Atan2(from.Y, from.X)
	turn := math.Atan2(to.Y, to.X) - a0
	if sweep && turn < 0 {
		turn += 2 * math.Pi
	} else if !sweep && turn > 0 {
		turn -= 2 * math.Pi
	}
	mid := t.at.Add(p).Mul(0.5)
	for i := 1; i < 2*svgSteps; i++ {
		s, c := math.Sincos(a0 + turn*float64(i)/(2*svgSteps))
		x, y := (c+center.X)*rx, (s+center.Y)*ry
		t.line(sim.Vec{X: mid.X + cos*x - sin*y, Y: mid.Y + sin*x + cos*y})
	}
	t.line(p)
}

func (t *tracer) ellipse(c sim.Vec, rx, ry float64) {
	t.at = sim.Vec{X: c.X + rx, Y: c.Y}
	t.arc(rx, ry, 0, false, true, sim.Vec{X: c.X - rx, Y: c.Y})
	t.arc(rx, ry, 0, false, true, sim.Vec{X: c.X + rx, Y: c.Y})
}

func (t *tracer) box(x, y, w, h, r float64) {
	at := func(x, y float64) sim.Vec { return sim.Vec{X: x, Y: y} }
	t.at = at(x+r, y)
	t.line(at(x+w-r, y))
	t.arc(r, r, 0, false, true, at(x+w, y+r))
	t.line(at(x+w, y+h-r))
	t.arc(r, r, 0, false, true, at(x+w-r, y+h))
	t.line(at(x+r, y+h))
	t.arc(r, r, 0, false, true, at(x, y+h-r))
	t.line(at(x, y+r))
	t.arc(r, r, 0, false, true, at(x+r, y))
}

// numbers yol metninden sayı okur. "1.5.5-2" gibi bitişik yazımlar geçerlidir.
type numbers struct {
	s   string
	err error
}

func (n *numbers) skip() { n.s = strings.TrimLeft(n.s, " ,\n\t") }

func (n *numbers) more() bool {
	n.skip()
	return n.err == nil && n.s != "" && strings.ContainsRune("+-.0123456789", rune(n.s[0]))
}

func (n *numbers) next() float64 {
	n.skip()
	end, dot := 0, false
	for end < len(n.s) {
		c := n.s[end]
		if (c == '-' || c == '+') && end > 0 || c == '.' && dot || !strings.ContainsRune("+-.0123456789", rune(c)) {
			break
		}
		dot = dot || c == '.'
		end++
	}
	v, err := strconv.ParseFloat(n.s[:end], 64)
	if err != nil && n.err == nil {
		n.err = err
	}
	n.s = n.s[end:]
	return v
}

// flag yay bayrağıdır; ardındaki sayıya bitişik yazılabilir.
func (n *numbers) flag() bool {
	n.skip()
	if n.s == "" {
		n.err = fmt.Errorf("eksik yay bayrağı")
		return false
	}
	v := n.s[0] == '1'
	n.s = n.s[1:]
	return v
}

func (t *tracer) path(d string) error {
	n := numbers{s: d}
	t.at = sim.Vec{}
	for n.skip(); n.s != "" && n.err == nil; n.skip() {
		cmd := n.s[0]
		n.s = n.s[1:]
		if cmd == 'z' || cmd == 'Z' {
			t.line(t.start)
			continue
		}
		lower := cmd | 0x20
		for first := true; first || n.more(); first = false {
			base := sim.Vec{}
			if cmd == lower {
				base = t.at
			}
			point := func() sim.Vec { x := n.next(); return base.Add(sim.Vec{X: x, Y: n.next()}) }
			curved := t.afterCurve
			t.afterCurve = false
			switch lower {
			case 'm':
				if first {
					t.at = point()
					t.start = t.at
					if !n.more() {
						t.list = append(t.list, segment{t.at, t.at})
					}
				} else {
					t.line(point())
				}
			case 'l':
				t.line(point())
			case 'h':
				t.line(sim.Vec{X: base.X + n.next(), Y: t.at.Y})
			case 'v':
				t.line(sim.Vec{X: t.at.X, Y: base.Y + n.next()})
			case 'c':
				c1, c2 := point(), point()
				t.cubic(c1, c2, point())
			case 's':
				c1 := t.at
				if curved {
					c1 = t.at.Mul(2).Sub(t.prev)
				}
				c2 := point()
				t.cubic(c1, c2, point())
			case 'q':
				q := point()
				p := point()
				t.cubic(t.at.Lerp(q, 2.0/3), p.Lerp(q, 2.0/3), p)
				t.afterCurve = false
			case 'a':
				rx, ry, tilt := n.next(), n.next(), n.next()
				large, sweep := n.flag(), n.flag()
				t.arc(rx, ry, tilt, large, sweep, point())
			default:
				return fmt.Errorf("bilinmeyen yol komutu %q", cmd)
			}
			if n.err != nil {
				return n.err
			}
		}
	}
	return n.err
}

// trace ikonun bütün çizgilerini çıkarır.
func (i icon) trace() ([]segment, error) {
	var file struct {
		Shapes []struct {
			XMLName xml.Name
			Attrs   []xml.Attr `xml:",any,attr"`
		} `xml:",any"`
	}
	if err := xml.Unmarshal([]byte(i), &file); err != nil {
		return nil, err
	}
	var t tracer
	for _, s := range file.Shapes {
		var d string
		v := map[string]float64{}
		for _, a := range s.Attrs {
			if a.Name.Local == "d" {
				d = a.Value
			} else if f, err := strconv.ParseFloat(a.Value, 64); err == nil {
				v[a.Name.Local] = f
			}
		}
		switch s.XMLName.Local {
		case "path":
			if err := t.path(d); err != nil {
				return nil, err
			}
		case "circle":
			t.ellipse(sim.Vec{X: v["cx"], Y: v["cy"]}, v["r"], v["r"])
		case "ellipse":
			t.ellipse(sim.Vec{X: v["cx"], Y: v["cy"]}, v["rx"], v["ry"])
		case "line":
			t.at = sim.Vec{X: v["x1"], Y: v["y1"]}
			t.line(sim.Vec{X: v["x2"], Y: v["y2"]})
		case "rect":
			t.box(v["x"], v["y"], v["width"], v["height"], max(v["rx"], v["ry"]))
		default:
			return nil, fmt.Errorf("bilinmeyen şekil %q", s.XMLName.Local)
		}
	}
	return t.list, nil
}

// raster ikonu px piksellik kare bir resme çizer.
func (i icon) raster(px int) (*image.RGBA, error) {
	list, err := i.trace()
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, px, px))
	k := float64(px) / svgSize
	cover := make([]float64, px*px)
	for _, s := range list {
		// Yalnızca çizginin değebileceği pikseller taranır.
		lo := func(a, b float64) int { return max(0, int((min(a, b)-svgStroke/2)*k)-1) }
		hi := func(a, b float64) int { return min(px-1, int((max(a, b)+svgStroke/2)*k)+1) }
		for y := lo(s.a.Y, s.b.Y); y <= hi(s.a.Y, s.b.Y); y++ {
			for x := lo(s.a.X, s.b.X); x <= hi(s.a.X, s.b.X); x++ {
				p := sim.Vec{X: (float64(x) + 0.5) / k, Y: (float64(y) + 0.5) / k}
				d := (svgStroke/2 - sim.SegDist(p, s.a, s.b)) * k
				cover[y*px+x] = max(cover[y*px+x], min(1, d+0.5))
			}
		}
	}
	for n, v := range cover {
		c := uint8(math.Round(255 * v))
		copy(img.Pix[4*n:], []uint8{c, c, c, c})
	}
	return img, nil
}
