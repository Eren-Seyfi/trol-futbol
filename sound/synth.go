// Package sound oyunun seslerini sağlar: vuruş, düdük ve menü sesleri kodla
// üretilir, tribün sesleri gerçek kayıtlardır (recording.go).
package sound

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
)

const Rate = 48000

// Wave tek kanallı, -1..1 aralığında örneklerdir.
type Wave []float64

func newWave(sec float64) Wave { return make(Wave, int(sec*Rate)) }

// PCM dalgayı Ebitengine'in beklediği biçime çevirir: 32 bit float, stereo.
func (w Wave) PCM() []byte {
	b := make([]byte, 0, len(w)*8)
	for _, v := range w {
		bits := math.Float32bits(float32(v))
		b = binary.LittleEndian.AppendUint32(b, bits)
		b = binary.LittleEndian.AppendUint32(b, bits)
	}
	return b
}

// normalize en yüksek örneği peak yapar.
func (w Wave) normalize(peak float64) Wave {
	top := 0.0
	for _, v := range w {
		top = max(top, math.Abs(v))
	}
	if top > 0 {
		for i := range w {
			w[i] *= peak / top
		}
	}
	return w
}

// fade başa ve sona kısa geçiş koyar; aksi halde "tık" sesi duyulur.
func (w Wave) fade(in, out float64) Wave {
	for i := range w {
		t, left := float64(i)/Rate, float64(len(w)-1-i)/Rate
		w[i] *= min(1, t/in) * min(1, left/out)
	}
	return w
}

func noise(sec float64, seed uint64) Wave {
	r, w := rand.New(rand.NewPCG(seed, 1)), newWave(sec)
	for i := range w {
		w[i] = r.Float64()*2 - 1
	}
	return w
}

// bandpass yalnızca freq çevresini geçirir; q büyüdükçe bant daralır.
func (w Wave) bandpass(freq, q float64) Wave {
	sin, cos := math.Sincos(2 * math.Pi * freq / Rate)
	alpha := sin / (2 * q)
	a0 := 1 + alpha
	b0, a1, a2 := alpha/a0, -2*cos/a0, (1-alpha)/a0
	out := make(Wave, len(w))
	var x1, x2, y1, y2 float64
	for i, x := range w {
		y := b0*(x-x2) - a1*y1 - a2*y2
		x1, x2, y1, y2 = x, x1, y, y1
		out[i] = y
	}
	return out
}

func decay(t, tau float64) float64 { return math.Exp(-t / tau) }

// thump frekansı hızla düşen vuruş sesidir (from -> to Hz).
func thump(sec, from, to, tau float64) Wave {
	w, phase := newWave(sec), 0.0
	for i := range w {
		t := float64(i) / Rate
		phase += 2 * math.Pi * (to + (from-to)*decay(t, 0.025)) / Rate
		w[i] = math.Sin(phase) * decay(t, tau)
	}
	return w
}

// slap kısa, filtrelenmiş gürültü patlamasıdır.
func slap(sec, freq, tau float64, seed uint64) Wave {
	w := noise(sec, seed).bandpass(freq, 0.8).normalize(1)
	for i := range w {
		w[i] *= decay(float64(i)/Rate, tau)
	}
	return w
}

// mix dalgaları verilen oranlarla toplar; uzunluk ilkininkidir.
func mix(a Wave, ga float64, b Wave, gb float64) Wave {
	out := make(Wave, len(a))
	for i := range a {
		out[i] = a[i] * ga
		if i < len(b) {
			out[i] += b[i] * gb
		}
	}
	return out
}

func Kick() Wave {
	return mix(thump(0.22, 260, 62, 0.06), 1, slap(0.05, 1900, 0.008, 2), 0.5).fade(0.001, 0.03).normalize(0.9)
}

func Block() Wave {
	return mix(thump(0.18, 180, 75, 0.045), 1, slap(0.08, 700, 0.02, 3), 0.6).fade(0.001, 0.03).normalize(0.8)
}

func Save() Wave {
	return mix(slap(0.16, 1100, 0.03, 4), 1, thump(0.16, 210, 90, 0.04), 0.7).fade(0.001, 0.03).normalize(0.8)
}

func Wall() Wave {
	return mix(thump(0.2, 130, 70, 0.05), 1, slap(0.06, 420, 0.015, 5), 0.4).fade(0.001, 0.04).normalize(0.7)
}

// Lunge kayarak hamle yapan oyuncunun kısa, boğuk "vuup" sesidir.
func Lunge() Wave {
	w := mix(thump(0.18, 110, 230, 0.07), 1, slap(0.18, 500, 0.05, 6), 0.25)
	return w.lowpass(900).fade(0.02, 0.06).normalize(0.5)
}

func Steal() Wave {
	return mix(Block(), 1, slap(0.1, 1200, 0.015, 7), 0.5).fade(0.001, 0.03).normalize(0.85)
}

// Post uyumsuz üst seslerle metalik çınlamadır.
func Post() Wave {
	w := newWave(0.9)
	for k, f := range []float64{523, 1187, 1893, 2741, 3820} {
		for i := range w {
			t := float64(i) / Rate
			w[i] += math.Sin(2*math.Pi*f*t) * decay(t, 0.22/(1+0.6*float64(k))) / (1 + 0.5*float64(k))
		}
	}
	return w.fade(0.001, 0.1).normalize(0.8)
}

// Whistle art arda düdükler çalar; blasts her birinin süresidir.
func Whistle(blasts ...float64) Wave {
	const gap = 0.11
	var out Wave
	for _, sec := range blasts {
		w, phase := newWave(sec), 0.0
		air := noise(sec, 8).bandpass(2900, 3).normalize(1)
		for i := range w {
			t := float64(i) / Rate
			// İçteki bilye hem perdeyi hem şiddeti titretir.
			pea := math.Sin(2 * math.Pi * 38 * t)
			phase += 2 * math.Pi * (2780 + 90*pea) / Rate
			w[i] = (math.Sin(phase)+0.2*math.Sin(2*phase))*(0.75+0.25*pea) + 0.04*air[i]
		}
		out = append(append(out, w.fade(0.012, 0.05)...), newWave(gap)...)
	}
	return out.normalize(0.5)
}

// lowpass cutoff üstündeki tiz sesleri kısar.
func (w Wave) lowpass(cutoff float64) Wave {
	k, y := 1-math.Exp(-2*math.Pi*cutoff/Rate), 0.0
	for i, x := range w {
		y += k * (x - y)
		w[i] = y
	}
	return w
}

func Blip(freq float64) Wave {
	w := newWave(0.09)
	for i := range w {
		t := float64(i) / Rate
		w[i] = (math.Sin(2*math.Pi*freq*t) + 0.3*math.Sin(4*math.Pi*freq*t)) * decay(t, 0.03)
	}
	return w.fade(0.002, 0.02).normalize(0.5)
}
