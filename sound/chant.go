package sound

import (
	"math"
	"math/rand/v2"
	"slices"
)

// Tezahürat "tak tak, tak-tak-tak" kalıbıdır. İnsan sesi kayıttır (Chant);
// alkış, davul ve düdük ayrı ayrı üretilir ve kaydın temposuna uyar. Hepsi
// aynı uzunluktadır, aynı anda çalınınca üst üste oturur.
const (
	chantBar  = 1.75 // bir kalıbın süresi (sn); kayıttaki grubun temposu
	chantBars = 4

	ChantLength = chantBar * chantBars
)

var (
	claps      = []float64{0, chantBar / 4, chantBar / 2, chantBar * 5 / 8, chantBar * 3 / 4}
	longToots  = claps[:2]
	shortToots = claps[2:]
)

// Beat t anının en son alkışa yakınlığıdır: vuruşta 1, sonra hızla söner.
func Beat(t float64) float64 {
	if t < 0 || t >= ChantLength {
		return 0
	}
	in, last := math.Mod(t, chantBar), 0.0
	for _, b := range claps {
		if b <= in {
			last = b
		}
	}
	return decay(in-last, 0.14)
}

// place sesi verilen anlara kopyalar.
func (w Wave) place(clip Wave, gain float64, at ...float64) {
	for _, t := range at {
		for i, v := range clip {
			if n := int(t*Rate) + i; n >= 0 && n < len(w) {
				w[n] += v * gain
			}
		}
	}
}

// Claps onlarca kişinin tam aynı anda olmayan alkışıdır.
func Claps() Wave {
	w := newWave(ChantLength)
	r := rand.New(rand.NewPCG(11, 4))
	for person := range 26 {
		// Avuç sesi 480-1000 Hz arasındadır; daha tizi cızırtıya benzer.
		hand := slap(0.09, 480+r.Float64()*520, 0.012+r.Float64()*0.01, uint64(person+20))
		late, gain := r.Float64()*0.035, 0.4+r.Float64()*0.6
		for bar := range chantBars {
			for _, b := range claps {
				w.place(hand, gain, float64(bar)*chantBar+b+late+r.Float64()*0.02)
			}
		}
	}
	return w.lowpass(1500).fade(0.002, 0.05).normalize(0.7)
}

// Drum tribündeki büyük davuldur.
func Drum() Wave {
	hit := mix(thump(0.42, 150, 68, 0.13), 1, slap(0.05, 500, 0.01, 8), 0.25)
	w := newWave(ChantLength)
	for bar := range chantBars {
		for _, b := range claps {
			gain := 0.75
			if b == 0 || b == 1 {
				gain = 1
			}
			w.place(hit, gain, float64(bar)*chantBar+b)
		}
	}
	return w.fade(0.002, 0.05).normalize(0.8)
}

// Trampet davulun aralarını doldurur: vurgular alkışla aynı anda, "hayalet"
// vuruşlar aralarda ve kısık; son kalıp tremoloyla biter.
type strike struct{ at, gain float64 }

var snareHits = func() (list []strike) {
	const sixteenth = chantBar / 16
	for bar := range chantBars {
		for i := range 16 {
			at := float64(i) * sixteenth
			gain := 0.0
			switch {
			case slices.ContainsFunc(claps, func(c float64) bool { return math.Abs(c-at) < 1e-6 }):
				gain = 1
			case i%2 == 0:
				gain = 0.45
			case i > 12 || bar%2 == 1 && i > 8:
				gain = 0.3
			}
			if gain > 0 {
				list = append(list, strike{float64(bar)*chantBar + at, gain})
			}
		}
	}
	return list
}()

// Snare tribündeki trampetlerdir.
func Snare() Wave {
	w := newWave(ChantLength)
	r := rand.New(rand.NewPCG(5, 9))
	// Telin hışırtısı bilerek pes ve çok kısa tutulur; uzunu cızırtıya benzer.
	hit := mix(slap(0.1, 820, 0.016, 41), 0.9, thump(0.1, 330, 205, 0.03), 0.7)
	for _, h := range snareHits {
		w.place(hit, h.gain*(0.85+r.Float64()*0.15), h.at+r.Float64()*0.008)
	}
	return w.lowpass(1700).fade(0.002, 0.05).normalize(0.7)
}

// DrumStrike davulcunun t anındaki eli için: o ana kadarki vuruş sayısı ve
// son vuruşa yakınlık (vuruşta 1, sonra söner).
func DrumStrike(t float64) (n int, near float64) {
	if t < 0 || t >= ChantLength {
		return 0, 0
	}
	in, last := math.Mod(t, chantBar), 0.0
	for _, b := range claps {
		if b <= in {
			n, last = n+1, b
		}
	}
	return n + int(t/chantBar)*len(claps), decay(in-last, 0.1)
}

// SnareStrike DrumStrike'ın trampet için olanıdır.
func SnareStrike(t float64) (n int, near float64) {
	if t < 0 || t >= ChantLength {
		return 0, 0
	}
	for _, h := range snareHits {
		if h.at > t {
			break
		}
		n, near = n+1, h.gain*decay(t-h.at, 0.05)
	}
	return n, near
}

// FanWhistle taraftar düdükleridir: hakeminkinden ince, kısa ve titreşimsiz.
func FanWhistle() Wave {
	toot := func(sec, freq float64) Wave {
		w := newWave(sec)
		for i := range w {
			t := float64(i) / Rate
			w[i] = math.Sin(2*math.Pi*freq*t) + 0.18*math.Sin(4*math.Pi*freq*t)
		}
		return w.fade(0.012, 0.04)
	}
	w := newWave(ChantLength)
	for bar := range chantBars {
		for i, freq := range []float64{1760, 1835} { // iki ayrı düdük
			off := float64(bar)*chantBar + float64(i)*0.018
			for _, b := range longToots {
				w.place(toot(0.26, freq), 0.5, off+b)
			}
			for _, b := range shortToots {
				w.place(toot(0.14, freq*1.12), 0.5, off+b)
			}
		}
	}
	return w.fade(0.002, 0.05).normalize(0.5)
}
