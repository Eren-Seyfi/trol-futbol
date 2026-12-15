package team

import (
	"bytes"
	"image/color"
)

// Palette çizimde kullanılan renklerdir. Kayıtlar sırayı tuttuğu için yeni
// renkler sona eklenmelidir. 0 saydamdır.
var Palette = []color.NRGBA{
	{},
	{255, 255, 255, 255}, {214, 48, 49, 255}, {126, 22, 40, 255}, {255, 126, 45, 255},
	{255, 203, 51, 255}, {120, 200, 70, 255}, {24, 120, 66, 255}, {64, 200, 190, 255},
	{90, 180, 250, 255}, {34, 88, 204, 255}, {22, 36, 92, 255}, {126, 70, 190, 255},
	{240, 120, 180, 255}, {140, 90, 50, 255}, {150, 158, 166, 255}, {28, 30, 36, 255},
}

// Pattern formanın desenidir.
type Pattern int

const (
	Plain Pattern = iota
	Stripes
	Hoops
	Halves
	Sash
	PatternCount = iota
)

var PatternNames = [PatternCount]string{"Düz", "Çubuklu", "Enine", "Yarım", "Çapraz"}

// Kit formadır; renkler Palette sırasıdır.
type Kit struct {
	Main, Trim, Keeper int
	Pattern            Pattern
}

func (k *Kit) repair(fresh Kit) {
	ok := func(v int) bool { return v > 0 && v < len(Palette) }
	if !ok(k.Main) || !ok(k.Trim) || !ok(k.Keeper) || k.Pattern < 0 || k.Pattern >= PatternCount {
		*k = fresh
	}
}

// ArtKind çizimin türüdür.
type ArtKind int

const (
	LogoArt ArtKind = iota
	FlagArt
)

// Size çizimin kare sayısıdır.
func (k ArtKind) Size() (w, h int) {
	if k == FlagArt {
		return 30, 20
	}
	return 24, 24
}

// Art kare kare boyanan bir resimdir; her bayt bir Palette sırasıdır.
type Art struct {
	W, H int
	Pix  []byte
}

func NewArt(k ArtKind) Art {
	w, h := k.Size()
	return Art{w, h, make([]byte, w*h)}
}

func (a Art) valid(k ArtKind) bool {
	w, h := k.Size()
	if a.W != w || a.H != h || len(a.Pix) != w*h {
		return false
	}
	for _, p := range a.Pix {
		if int(p) >= len(Palette) {
			return false
		}
	}
	return true
}

func (a Art) Clone() Art { a.Pix = bytes.Clone(a.Pix); return a }

func (a Art) Equal(b Art) bool { return a.W == b.W && a.H == b.H && bytes.Equal(a.Pix, b.Pix) }

func (a Art) in(x, y int) bool { return x >= 0 && y >= 0 && x < a.W && y < a.H }

// At kareyi verir; dışarısı saydamdır.
func (a Art) At(x, y int) byte {
	if !a.in(x, y) {
		return 0
	}
	return a.Pix[y*a.W+x]
}

// Dot size karelik fırçayla boyar. mirror aynısını sağ yarıya da yapar.
func (a Art) Dot(x, y, size int, clr byte, mirror bool) {
	x, y = x-(size-1)/2, y-(size-1)/2
	for dy := range size {
		for dx := range size {
			px, py := x+dx, y+dy
			if !a.in(px, py) {
				continue
			}
			a.Pix[py*a.W+px] = clr
			if mirror {
				a.Pix[py*a.W+a.W-1-px] = clr
			}
		}
	}
}

// Line iki kare arasını boşluksuz boyar: hızlı sürüklemede çizgi kopmaz.
func (a Art) Line(x0, y0, x1, y1, size int, clr byte, mirror bool) {
	n := max(abs(x1-x0), abs(y1-y0))
	if n == 0 {
		a.Dot(x0, y0, size, clr, mirror)
		return
	}
	for i := 0; i <= n; i++ {
		round := func(from, to int) int { return from + (2*(to-from)*i+sign(to-from)*n)/(2*n) }
		a.Dot(round(x0, x1), round(y0, y1), size, clr, mirror)
	}
}

// Fill kareye bağlı aynı renkli bölgeyi boyar.
func (a Art) Fill(x, y int, clr byte) {
	old := a.At(x, y)
	if !a.in(x, y) || old == clr {
		return
	}
	todo := [][2]int{{x, y}}
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if !a.in(p[0], p[1]) || a.At(p[0], p[1]) != old {
			continue
		}
		a.Pix[p[1]*a.W+p[0]] = clr
		todo = append(todo, [2]int{p[0] + 1, p[1]}, [2]int{p[0] - 1, p[1]}, [2]int{p[0], p[1] + 1}, [2]int{p[0], p[1] - 1})
	}
}

func abs(v int) int { return max(v, -v) }

func sign(v int) int {
	if v < 0 {
		return -1
	}
	return 1
}

// paint her kareyi işlevin verdiği renkle boyar; koordinatlar kare
// ortasıdır ve -1..1 arasındadır.
func paint(k ArtKind, f func(x, y float64) int) Art {
	a := NewArt(k)
	for y := range a.H {
		for x := range a.W {
			a.Pix[y*a.W+x] = byte(f((2*float64(x)+1)/float64(a.W)-1, (2*float64(y)+1)/float64(a.H)-1))
		}
	}
	return a
}

// shield armanın biçimidir: 1'den küçükse nokta içeridedir.
func shield(x, y float64) float64 {
	if y < 0 {
		return max(x/0.85, -x/0.85, -y/0.92)
	}
	return max(x, -x)/0.85 + y*y*y*1.1
}

// shieldArt resmi arma biçiminde keser, kenarını edge rengine boyar.
func shieldArt(f func(x, y float64) int, edge int) Art {
	return paint(LogoArt, func(x, y float64) int {
		switch d := shield(x, y); {
		case d > 1:
			return 0
		case d > 0.82:
			return edge
		}
		return f(x, y)
	})
}

// Templates çizime başlamak için takım renklerinde hazır resimlerdir.
func Templates(k ArtKind, kit Kit) []Art {
	m, t := kit.Main, kit.Trim
	pick := func(b bool) int {
		if b {
			return m
		}
		return t
	}
	if k == FlagArt {
		return []Art{
			paint(k, func(x, y float64) int { return pick(x*x*2.25+y*y > 0.3) }), // ortada daire
			paint(k, func(x, y float64) int { return pick(y < -0.33 || y > 0.33) }),
			paint(k, func(x, y float64) int { return pick(int((x+1)*3)%2 == 0) }),
			paint(k, func(x, y float64) int { return pick(y > x) }),
			paint(k, func(x, y float64) int { return pick((x > -0.2 && x < 0.2) == (y > -0.3 && y < 0.3)) }),
		}
	}
	crest := func(in func(x, y float64) bool) Art {
		return shieldArt(func(x, y float64) int { return pick(!in(x, y)) }, t)
	}
	return []Art{
		crest(func(x, y float64) bool { return x*x+(y+0.15)*(y+0.15) < 0.14 }),
		crest(func(x, y float64) bool { return int((x+1)*5)%2 == 0 }),
		crest(func(x, y float64) bool { return y > x*0.9-0.2 && y < x*0.9+0.25 }),
		paint(k, func(x, y float64) int {
			switch r := x*x + y*y; {
			case r > 0.92:
				return 0
			case r > 0.62 || r < 0.12:
				return t
			}
			return m
		}),
	}
}
