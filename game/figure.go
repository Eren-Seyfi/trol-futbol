package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"futbol/team"
)

var (
	// İlk team.Skins tanesi futbolcu kartlarınındır, sonrakiler tribünde görülür.
	skins = [...]color.NRGBA{
		{248, 212, 180, 255}, {232, 184, 146, 255}, {205, 150, 108, 255}, {150, 100, 68, 255}, {98, 64, 46, 255},
		{255, 228, 206, 255}, {238, 196, 150, 255}, {180, 124, 84, 255}, {122, 80, 56, 255}, {74, 48, 38, 255},
	}
	hairs = [team.Hairs]color.NRGBA{
		{30, 24, 24, 255}, {58, 38, 28, 255}, {110, 70, 36, 255}, {214, 170, 88, 255}, {176, 78, 36, 255}, {170, 170, 176, 255},
	}
)

func paletteColor(i int) color.NRGBA { return team.Palette[i] }

func darker(c color.NRGBA) color.NRGBA { return color.NRGBA{c.R / 2, c.G / 2, c.B / 2, c.A} }

// look önden görünen bir insanın görünüşüdür: kartlardaki futbolcular ve
// tribündeki taraftarlar aynı çizimi kullanır.
type look struct {
	skin, hair, cut int
	shirt, trim     color.NRGBA
	pattern         team.Pattern
	pose            pose
	gear            [team.ItemCount]bool
	flag            *ebiten.Image
	woman, child    bool
	glasses         bool
}

// Yalnızca tribündeki saçlar; kartlardakiler 0..team.Cuts-1'dir.
const (
	cutLong    = team.Cuts + iota // omuzdan uzun
	cutTail                       // at kuyruğu
	cutBun                        // topuz
	cutBraids                     // iki örgü
	cutAfro                       // kabarık kıvırcık
	cutHijab                      // başörtüsü, takım renginde
	cutGrandpa                    // tepesi açık, bıyıklı
)

const childSize = 0.74 // çocuğun boyunun yetişkine oranı

// pose insanın duruşudur. Tribündeki hareketler bu duruşların art arda
// gelmesiyle oluşur.
type pose int

const (
	poseIdle  pose = iota
	poseUp         // iki kol havada
	poseOpen       // alkış: eller ayrık
	poseClap       // alkış: eller birleşik
	poseFist       // tek yumruk havada
	poseScarf      // atkı başın üstünde gergin
	poseHead       // eller başta (gol yedi)
	poseHitL       // davul: sol el vuruyor
	poseHitR       // davul: sağ el vuruyor
	poseCount = iota
)

// arms duruşun dirsek ve el yerleridir; önce sol, sonra sağ kol.
var arms = [poseCount][2]struct{ elbow, hand [2]float64 }{
	poseIdle:  {{[2]float64{-10, -20}, [2]float64{-12, -13}}, {[2]float64{10, -20}, [2]float64{12, -13}}},
	poseUp:    {{[2]float64{-12, -32}, [2]float64{-13, -42}}, {[2]float64{12, -32}, [2]float64{13, -42}}},
	poseOpen:  {{[2]float64{-12, -20}, [2]float64{-9, -28}}, {[2]float64{12, -20}, [2]float64{9, -28}}},
	poseClap:  {{[2]float64{-10, -19}, [2]float64{-1.4, -26}}, {[2]float64{10, -19}, [2]float64{1.4, -26}}},
	poseFist:  {{[2]float64{-10, -20}, [2]float64{-11, -14}}, {[2]float64{12, -34}, [2]float64{11, -46}}},
	poseScarf: {{[2]float64{-14, -34}, [2]float64{-16, -46}}, {[2]float64{14, -34}, [2]float64{16, -46}}},
	poseHead:  {{[2]float64{-14, -35}, [2]float64{-6.5, -41}}, {[2]float64{14, -35}, [2]float64{6.5, -41}}},
	poseHitL:  {{[2]float64{-12, -20}, [2]float64{-8, -18}}, {[2]float64{13, -24}, [2]float64{12, -33}}},
	poseHitR:  {{[2]float64{-13, -24}, [2]float64{-12, -33}}, {[2]float64{12, -20}, [2]float64{8, -18}}},
}

// loud bağıran, yani ağzı açık duruşlardır.
func (p pose) loud() bool { return p == poseUp || p == poseFist || p == poseScarf }

// figure ayakları (x, y) noktasında duran, s ölçekli insanı çizer. Kolları
// aşağıdayken boyu yaklaşık 44 birimdir.
func (c canvas) figure(x, y, s float64, l look) {
	if l.child {
		s *= childSize
	}
	at := func(dx, dy float64) (float64, float64) { return x + dx*s, y + dy*s }
	dot := func(dx, dy, r float64, clr color.Color) { px, py := at(dx, dy); c.circle(px, py, r*s, clr) }
	bar := func(x0, y0, x1, y1, w float64, clr color.Color) {
		ax, ay := at(x0, y0)
		bx, by := at(x1, y1)
		c.capsule(ax, ay, bx, by, w*s, clr)
	}
	skin, hair := skins[l.skin], hairs[l.hair]
	arm := arms[l.pose]
	hand := arm[1].hand

	if l.gear[team.Flags] && l.flag != nil { // sopa arkada, bayrak başın üstünde
		tilt := 2.0
		if l.pose != poseIdle {
			tilt = 7
		}
		bar(hand[0], hand[1]+6, hand[0]+tilt, -64, 1.6, color.NRGBA{190, 160, 110, 255})
		px, py := at(hand[0]+tilt, -65)
		c.image(l.flag, px, py, 25*s, 16.7*s)
	}
	if l.gear[team.Wig] {
		for i := range 9 {
			sin, cos := math.Sincos(math.Pi * (float64(i)/8*1.5 + 0.75))
			clr := l.shirt
			if i%2 == 1 {
				clr = l.trim
			}
			dot(cos*9, -36+sin*9, 5.5, clr)
		}
	}
	// Bacaklar ve gövde
	for _, side := range []float64{-1, 1} {
		bar(side*3.6, -10, side*3.6, -2, 5, darker(l.trim))
		bar(side*3.6, -2, side*4.4, -1.5, 5, ink)
	}
	// Başın ve gövdenin arkasında kalan saçlar
	if !l.gear[team.Wig] {
		switch l.cut {
		case cutLong:
			bar(-5, -38, -6, -24, 6, hair)
			bar(5, -38, 6, -24, 6, hair)
		case cutTail:
			bar(4, -41, 10, -38, 4, hair)
			bar(10, -38, 10.5, -27, 4, hair)
		case cutBraids:
			for _, side := range []float64{-1, 1} {
				bar(side*7, -37, side*8.5, -24, 3, hair)
				dot(side*8.5, -24, 2, l.trim)
			}
		case cutBun:
			if !l.gear[team.Cap] {
				dot(0, -46, 4.2, hair)
			}
		case cutAfro:
			dot(0, -39, 11, hair)
		}
	}
	wide := 15.0
	if l.woman {
		wide = 13
	}
	bar(0, -23, 0, -13, wide+1.5, darker(l.shirt))
	bar(0, -23, 0, -13, wide, l.shirt)
	switch l.pattern {
	case team.Stripes:
		for _, dx := range []float64{-5, 0, 5} {
			bar(dx, -28+math.Abs(dx)*0.4, dx, -9-math.Abs(dx)*0.4, 1.9, l.trim)
		}
	case team.Hoops:
		for _, dy := range []float64{-25, -19, -13} {
			bar(-6, dy, 6, dy, 2.2, l.trim)
		}
	case team.Halves:
		bar(4, -24, 4, -13, 7.5, l.trim)
	case team.Sash:
		bar(-5, -26, 5, -11, 3.4, l.trim)
	}
	drawArms := func() {
		for i, a := range arm {
			bar(float64(2*i-1)*7.5, -26, a.elbow[0], a.elbow[1], 5, l.shirt)
			bar(a.elbow[0], a.elbow[1], a.hand[0], a.hand[1], 3.8, skin)
		}
	}
	if l.pose != poseHead { // eller baştayken kollar başın önündedir
		drawArms()
	}

	// Baş
	bar(0, -30, 0, -32, 5, skin)
	if l.cut == cutHijab {
		dot(0, -36.2, 9, l.trim)
		bar(-4.5, -28, 4.5, -28, 6, l.trim)
		dot(0, -35.6, 6.4, skin)
	} else {
		dot(0, -36, 7.6, skin)
	}
	head := hair
	if !l.gear[team.Wig] && !l.gear[team.Cap] {
		switch l.cut {
		case 0: // kısa
			bar(-4.5, -41, 4.5, -41, 4.5, head)
		case 1: // dik
			for _, dx := range []float64{-4.5, -1.5, 1.5, 4.5} {
				bar(dx, -41, dx*1.2, -44.5, 2.6, head)
			}
		case 2: // uzun
			bar(-4.5, -41, 4.5, -41, 5, head)
			bar(-7, -39, -7, -31, 3, head)
			bar(7, -39, 7, -31, 3, head)
		case 3: // kıvırcık
			for _, p := range [][2]float64{{-6, -39}, {-4, -43}, {0, -44.5}, {4, -43}, {6, -39}} {
				dot(p[0], p[1], 3.4, head)
			}
		case 4: // dazlak, sakallı
			bar(-4.5, -31.5, 4.5, -31.5, 3.4, head)
			dot(0, -35, 5.6, skin)
		case cutLong, cutTail, cutBun, cutBraids: // alnın üstü
			bar(-4.8, -41, 4.8, -41, 4.6, head)
			bar(-6.6, -39, -7, -36, 2.4, head)
			bar(6.6, -39, 7, -36, 2.4, head)
		case cutAfro:
			bar(-4.5, -42, 4.5, -42, 4.6, head)
		case cutGrandpa:
			dot(-7, -37, 2.2, head)
			dot(7, -37, 2.2, head)
			bar(-2.6, -34.1, 2.6, -34.1, 1.5, head)
		}
	}
	if l.glasses {
		bar(-6.5, -36.8, 6.5, -36.8, 0.9, ink)
		for _, side := range []float64{-1, 1} {
			dot(side*2.9, -36.5, 2.5, ink)
			dot(side*2.9, -36.5, 1.8, color.NRGBA{226, 238, 244, 255})
		}
	}
	dot(-2.8, -36.5, 1, ink)
	dot(2.8, -36.5, 1, ink)
	if l.pose.loud() {
		dot(0, -32.6, 1.9, color.NRGBA{120, 30, 30, 255})
	} else {
		bar(-1.6, -32.8, 1.6, -32.8, 0.8, color.NRGBA{120, 60, 50, 255})
	}

	if l.pose == poseHead {
		drawArms()
	}

	// Eşyalar
	if l.gear[team.Paint] {
		for _, side := range []float64{-1, 1} {
			bar(side*4.4, -34.8, side*5.8, -34.8, 1.3, l.shirt)
			bar(side*4.4, -33.2, side*5.6, -33.2, 1.3, l.trim)
		}
	}
	if l.gear[team.Cap] {
		bar(-4, -41.5, 4, -41.5, 7, l.shirt)
		bar(-6, -39.5, 8.5, -39.5, 2.4, l.trim)
	}
	if l.gear[team.Scarf] && l.pose == poseScarf {
		bar(-15, -46, 15, -46, 5, l.trim)
		for _, dx := range []float64{-11, -4, 4, 11} {
			bar(dx, -47.2, dx, -44.8, 2.6, l.shirt)
		}
	} else if l.gear[team.Scarf] {
		bar(-6, -28.6, 6, -28.6, 4.6, l.trim)
		bar(5, -27, 6, -16, 4.2, l.trim)
		for _, dx := range []float64{-5, 0} {
			bar(dx, -29.4, dx, -27.8, 2.4, l.shirt)
		}
		bar(4.6, -22.5, 6.6, -22.5, 2.2, l.shirt)
		bar(4.8, -18, 6.8, -18, 2.2, l.shirt)
	}
	if l.gear[team.Whistle] {
		bar(0, -32.4, 3.6, -31.6, 2.4, gold)
		dot(4.4, -31, 1.9, gold)
	}
	if l.gear[team.Megaphone] {
		bar(2, -32.5, 6, -33.5, 2.4, white)
		bar(7, -34, 10, -34.8, 5, white)
		bar(12.5, -35.4, 12.7, -35.4, 9, color.NRGBA{214, 48, 49, 255})
	}
	if l.gear[team.Drum] {
		dot(0, -15, 10, darker(l.trim))
		dot(0, -15, 8.6, color.NRGBA{240, 232, 214, 255})
	}
	if l.gear[team.Snare] {
		bar(-6, -13, 6, -13, 8, l.trim)
		bar(-6, -10, 6, -10, 1.4, gold)
		bar(-6.5, -16.5, 6.5, -16.5, 3, color.NRGBA{240, 232, 214, 255})
	}
	if l.gear[team.Drum] || l.gear[team.Snare] { // çubuklar
		for i, a := range arm {
			side := float64(2*i - 1)
			dx, dy := -side*6, 1.5 // inik el davula, kalkık el havaya bakar
			if a.hand[1] < -25 {
				dx, dy = -side*3, -8
			}
			bar(a.hand[0], a.hand[1], a.hand[0]+dx, a.hand[1]+dy, 1.7, color.NRGBA{190, 160, 110, 255})
			if l.gear[team.Drum] {
				dot(a.hand[0]+dx, a.hand[1]+dy, 2.3, white)
			}
		}
	}
}

// image resmi verilen dikdörtgene yayar. Çizimler kare kare kalsın diye
// yumuşatılmaz.
func (c canvas) image(img *ebiten.Image, x, y, w, h float64) {
	if img == nil {
		return
	}
	px, py := c.xy(x, y)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterPixelated}
	b := img.Bounds()
	op.GeoM.Scale(w*c.scale/float64(b.Dx()), h*c.scale/float64(b.Dy()))
	op.GeoM.Translate(float64(px), float64(py))
	c.img.DrawImage(img, op)
}

// artImage çizimi ekrana basılabilir resme çevirir.
func artImage(a team.Art) *ebiten.Image {
	img := ebiten.NewImage(a.W, a.H)
	pix := make([]byte, 4*a.W*a.H)
	for i, p := range a.Pix {
		if k := team.Palette[p]; k.A > 0 { // renkler ya tam saydam ya tam opak
			copy(pix[4*i:], []byte{k.R, k.G, k.B, 255})
		}
	}
	img.WritePixels(pix)
	return img
}

// fit yazıyı sığmıyorsa küçülterek çizer.
func (c canvas) fit(s string, x, y, size, room float64, align text.Align, clr color.Color) {
	if w := textWidth(s, size); w > room {
		size *= room / w
	}
	c.text(s, x, y, size, align, clr)
}

var tierColors = [...][2]color.NRGBA{ // zemin, kenar
	team.Bronze: {{112, 72, 46, 255}, {198, 138, 92, 255}},
	team.Silver: {{84, 96, 108, 255}, {196, 208, 220, 255}},
	team.Gold:   {{140, 104, 24, 255}, {255, 209, 72, 255}},
	team.Legend: {{70, 34, 104, 255}, {214, 150, 255, 255}},
}

var roleShort = [...]string{"KAL", "DEF", "ORT", "FOR"}

const cardW, cardH = 148.0, 206.0

// card futbolcu kartıdır; sol üst köşesi (x, y).
func (c canvas) card(x, y float64, p team.Card, kit team.Kit, lit bool) {
	t := tierColors[p.Tier()]
	if lit {
		c.rect(x-4, y-4, cardW+8, cardH+8, gold)
	}
	c.rect(x, y, cardW, cardH, t[1])
	c.rect(x+3, y+3, cardW-6, cardH-6, t[0])
	c.rect(x+3, y+118, cardW-6, 24, color.NRGBA{0, 0, 0, 110})
	c.text(itoa(p.Overall()), x+28, y+26, 32, text.AlignCenter, white)
	c.text(roleShort[p.Role], x+28, y+50, 14, text.AlignCenter, t[1])
	if p.Trait != 0 {
		c.icon(traitIcons[p.Trait], x+28, y+80, 24, gold)
	}
	c.figure(x+94, y+116, 2.35, cardLook(p, kit))
	c.fit(p.Name, x+cardW/2, y+130, 15, cardW-12, text.AlignCenter, white)
	for i, v := range p.Stats() {
		sx, sy := x+12+float64(i%2)*68, y+155+float64(i/2)*18
		c.text(team.StatNames[i], sx, sy, 12, text.AlignStart, t[1])
		clr := white
		if v >= 85 {
			clr = gold
		}
		c.text(itoa(v), sx+54, sy, 14, text.AlignEnd, clr)
	}
}

func cardLook(p team.Card, kit team.Kit) look {
	l := look{skin: p.Skin, hair: p.Hair, cut: p.Cut, shirt: paletteColor(kit.Main), trim: paletteColor(kit.Trim), pattern: kit.Pattern}
	if p.Role == team.Keeper {
		l.shirt, l.pattern = paletteColor(kit.Keeper), team.Plain
	}
	return l
}
