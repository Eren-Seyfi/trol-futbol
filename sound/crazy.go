package sound

import "math"

// Trol modunun çizgi film sesleri.

// glide frekansı from'dan to'ya kayan yumuşak bir tondur; wobble titreşimdir (Hz).
func glide(sec, from, to, wobble, depth float64) Wave {
	w, phase := newWave(sec), 0.0
	for i := range w {
		t := float64(i) / Rate
		f := from * math.Pow(to/from, t/sec) * (1 + depth*math.Sin(2*math.Pi*wobble*t))
		phase += 2 * math.Pi * f / Rate
		w[i] = math.Sin(phase) + 0.15*math.Sin(2*phase)
	}
	return w
}

// Bonk kafaya inen terliğin tok "tonk" sesidir.
func Bonk() Wave {
	w := mix(thump(0.3, 330, 190, 0.06), 1, thump(0.3, 820, 700, 0.03), 0.35)
	return w.fade(0.002, 0.08).normalize(0.8)
}

// Splat patlayan domatesin ıslak, boğuk sesidir.
func Splat() Wave {
	w := mix(slap(0.22, 420, 0.05, 21), 1, thump(0.22, 170, 70, 0.06), 0.8)
	return w.lowpass(1100).fade(0.004, 0.08).normalize(0.7)
}

// Slip kayıp düşenin aşağı inen kaydırmalı düdüğüdür.
func Slip() Wave { return glide(0.5, 1150, 300, 11, 0.02).fade(0.02, 0.12).normalize(0.55) }

// Boing çalımın yay sesidir.
func Boing() Wave {
	w := glide(0.45, 170, 330, 17, 0.16)
	for i := range w {
		w[i] *= decay(float64(i)/Rate, 0.16)
	}
	return w.fade(0.004, 0.1).normalize(0.7)
}

// Bark köpeğin iki havlamasıdır.
func Bark() Wave {
	one := func(top float64) Wave {
		w := glide(0.17, top, top*0.52, 33, 0.07)
		for i := range w { // ağız açılır, hemen kapanır
			t := float64(i) / Rate
			w[i] = math.Tanh(2.2*w[i]) * decay(t, 0.07)
		}
		return w.lowpass(1300).fade(0.006, 0.05)
	}
	out := append(one(520), newWave(0.09)...)
	return append(out, one(470)...).normalize(0.75)
}

// Meow kedinin yükselip alçalan sesidir.
func Meow() Wave {
	w, phase := newWave(0.62), 0.0
	for i := range w {
		t := float64(i) / Rate / 0.62
		f := 520 + 330*math.Sin(math.Pi*math.Pow(t, 0.7))
		phase += 2 * math.Pi * f * (1 + 0.012*math.Sin(2*math.Pi*6*t)) / Rate
		// Ağız açıldıkça üst sesler belirir.
		open := math.Sin(math.Pi * t)
		w[i] = (math.Sin(phase) + 0.5*open*math.Sin(2*phase) + 0.25*open*math.Sin(3*phase)) * math.Pow(open, 0.6)
	}
	return w.lowpass(1700).fade(0.02, 0.08).normalize(0.6)
}
