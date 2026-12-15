package sound

import (
	"math"
	"math/rand/v2"
	"sync"
)

// Bu dosya "GOOOL!" diye bağıran insan sesini üretir; Cheer onu gerçek
// tribün kaydının altına karıştırır.

// mouth ağzın bir andaki biçimidir: rezonanslar (formant), ses şiddeti ve
// perde çarpanı. Aradaki anlar doğrusal geçişle doldurulur.
type mouth struct {
	at      float64    // saniye
	formant [5]float64 // Hz
	loud    float64
	pitch   float64
	clear   float64 // üçüncü rezonansa ek güç: bağırışın netliği
}

// Bağırırken ağız açık olduğundan rezonanslar konuşmadakinden geniştir.
var bandwidth = [5]float64{100, 125, 175, 250, 330}

// onset kelimenin başındaki ünsüzün süresidir; kelime uzatılınca bu kısım
// uzamaz, çünkü insan "G"yi değil "O"yu uzatır.
const onset = 0.13

// goool "GOOOL!" kelimesinin ağız hareketleridir.
var goool = []mouth{
	{0.00, [5]float64{250, 1050, 2200, 3300, 4200}, 0.00, 0.80, 0}, // G: ağız kapalı
	{0.05, [5]float64{260, 1050, 2200, 3300, 4200}, 0.12, 0.82, 0},
	{0.07, [5]float64{330, 1000, 2250, 3300, 4200}, 0.60, 0.85, 0.05}, // G patlar
	{0.13, [5]float64{520, 880, 2450, 3400, 4300}, 1.00, 0.95, 0.10},  // O
	{0.45, [5]float64{540, 880, 2500, 3400, 4300}, 1.00, 1.12, 0.10},
	{1.25, [5]float64{520, 860, 2500, 3400, 4300}, 0.90, 1.05, 0.10},
	{1.40, [5]float64{350, 1600, 2700, 3500, 4300}, 1.30, 0.98, 0.01}, // ince L
	{1.75, [5]float64{330, 1680, 2750, 3500, 4300}, 1.00, 0.88, 0},
	{1.95, [5]float64{320, 1650, 2700, 3500, 4300}, 0.00, 0.80, 0},
}

// pose kelimenin t anındaki ağız biçimini hesaplar.
func pose(word []mouth, t float64) mouth {
	if t <= word[0].at {
		return word[0]
	}
	for i := 1; i < len(word); i++ {
		a, b := word[i-1], word[i]
		if t > b.at {
			continue
		}
		k := (t - a.at) / (b.at - a.at)
		k = k * k * (3 - 2*k) // ağız yumuşak hızlanıp yavaşlar
		mid := func(x, y float64) float64 { return x + (y-x)*k }
		m := mouth{at: t, loud: mid(a.loud, b.loud), pitch: mid(a.pitch, b.pitch), clear: mid(a.clear, b.clear)}
		for f := range m.formant {
			m.formant[f] = mid(a.formant[f], b.formant[f])
		}
		return m
	}
	last := word[len(word)-1]
	last.loud = 0
	return last
}

// person kalabalıktaki tek kişidir.
type person struct {
	freq    float64 // ses perdesi (Hz)
	size    float64 // rezonans çarpanı (1'den büyük: daha ince sesli)
	stretch float64 // kelimeyi uzatma oranı
	late    float64 // kaç saniye geç başladığı
	gain    float64
	pan     float64 // -1 sol, 1 sağ
	rough   float64 // sesin çatallanması, 0 pürüzsüz
	free    float64 // kendi ezgisine ne kadar saptığı (0.05 = yüzde 5)
}

// tune kişiye özgü, yumuşakça gezinen bir ezgidir (ortalaması 0, en fazla ±1).
type tune [8]float64

func newTune(r *rand.Rand) (n tune) {
	for i := range n {
		n[i] = r.Float64()*2 - 1
	}
	return n
}

// at ezginin t saniyesindeki değeridir; noktalar arası 0.35 saniyedir.
func (n tune) at(t float64) float64 {
	x := t / 0.35
	i := int(x)
	k := x - float64(i)
	k = k * k * (3 - 2*k)
	return n[i%len(n)]*(1-k) + n[(i+1)%len(n)]*k
}

// say kelimeyi tek kişiye söyletir.
func say(r *rand.Rand, word []mouth, sec float64, who person) Wave {
	const block = 48 // ağız biçimi her milisaniyede güncellenir
	w := newWave(sec)
	var a, b, c, y1, y2 [5]float64
	var p1, p2 float64 // ek netlik rezonansının belleği
	var m mouth
	phase, wobble := r.Float64(), r.Float64()*2*math.Pi
	rate := 4.5 + 1.5*r.Float64()
	jitter, shimmer, drift := 1.0, 1.0, 0.0
	melody, swell := newTune(r), newTune(r)
	var accent [5]float64 // herkesin ağzı biraz farklıdır
	for k := range accent {
		accent[k] = who.size * (1 + 0.6*who.free*(r.Float64()*2-1))
	}
	odd := false
	for i := range w {
		t := float64(i)/Rate - who.late
		if t < 0 {
			continue
		}
		if i%block == 0 {
			at := t
			if at > onset {
				at = onset + (t-onset)/who.stretch
			}
			m = pose(word, at)
			m.pitch *= 1 + who.free*melody.at(t)
			m.loud *= 1 + 3*who.free*swell.at(t)
			drift = drift*0.995 + 0.0025*(r.Float64()*2-1) // perde hafifçe gezinir
			for k, f := range m.formant {
				c[k] = -math.Exp(-2 * math.Pi * bandwidth[k] / Rate)
				b[k] = 2 * math.Exp(-math.Pi*bandwidth[k]/Rate) * math.Cos(2*math.Pi*f*accent[k]/Rate)
				a[k] = 1 - b[k] - c[k]
			}
		}
		step := who.freq * m.pitch * jitter * (1 + drift + 0.012*math.Sin(2*math.Pi*rate*t+wobble)) / Rate
		if phase += step; phase >= 1 {
			phase--
			// Ses tellerinin her titreşimi biraz farklıdır; yoksa robot gibi duyulur.
			jitter = 1 + 0.012*(r.Float64()*2-1)
			shimmer = 1 + 0.12*(r.Float64()*2-1)
			if odd = !odd; odd { // zorlanan seste her ikinci titreşim zayıflar
				shimmer *= 1 - who.rough
			}
		}
		breath := 0.02 * (r.Float64()*2 - 1) * (1 - phase)
		x := ((2*phase-1-blep(phase, step))*shimmer + breath) * m.loud
		p := a[2]*x + b[2]*p1 + c[2]*p2
		p1, p2 = p, p1
		for k := range a { // rezonanslar art arda: boğaz ve ağız boşluğu
			x = a[k]*x + b[k]*y1[k] + c[k]*y2[k]
			y1[k], y2[k] = x, y1[k]
		}
		w[i] = x + m.clear*p
	}
	return w
}

// normalize iki kanalı aynı oranda ölçekler, böylece yön bilgisi bozulmaz.
func (s Stereo) normalize(peak float64) Stereo {
	top := 0.0
	for _, w := range s {
		for _, v := range w {
			top = max(top, math.Abs(v))
		}
	}
	if top > 0 {
		for _, w := range s {
			for i := range w {
				w[i] *= peak / top
			}
		}
	}
	return s
}

func (s Stereo) each(f func(ch int, w Wave) Wave) Stereo {
	return Stereo{f(0, s[0]), f(1, s[1])}
}

// shout kelimeyi bir kalabalığa söyletir. Herkes ayrı çekirdekte hesaplanır.
func shout(word []mouth, sec float64, seed uint64, crowd []person) Stereo {
	voices := make([]Wave, len(crowd))
	var wg sync.WaitGroup
	for i, who := range crowd {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(seed, uint64(i)))
			voices[i] = say(r, word, sec, who).normalize(1)
		})
	}
	wg.Wait()
	out := Stereo{newWave(sec), newWave(sec)}
	for i, who := range crowd {
		sin, cos := math.Sincos((who.pan + 1) * math.Pi / 4)
		for j, v := range voices[i] {
			out[0][j] += v * who.gain * cos
			out[1][j] += v * who.gain * sin
		}
	}
	return out
}

// people rastgele bir kalabalık kurar. spread başlangıçların en fazla kaç
// saniyeye yayılacağını, loose ise uzunlukların ne kadar değişeceğini belirler.
func people(seed uint64, n int, gain, spread, loose float64) []person {
	r, list := rand.New(rand.NewPCG(seed, 77)), make([]person, n)
	for i := range list {
		high := r.Float64()
		list[i] = person{
			freq:    230 + 210*high, // bağıran insanın sesi konuşmadan çok daha incedir
			size:    1.06 + 0.14*high + 0.05*r.Float64(),
			stretch: 1 + loose*(r.Float64()*1.4-0.4), // çoğu kişi uzatır
			late:    spread * r.Float64(),
			gain:    gain / math.Sqrt(float64(n)) * (0.5 + 0.5*r.Float64()),
			pan:     r.Float64()*2 - 1,
			rough:   0.22 * r.Float64(),
			free:    0.03 + 0.05*r.Float64(),
		}
	}
	return list
}

// bright freq üstünü gain kat güçlendirir. Bağıran insanın sesi normal
// konuşmadan daha parlaktır; bu olmadan ses boğuk kalır.
func (w Wave) bright(freq, gain float64) Wave {
	out := make(Wave, len(w))
	low := append(Wave(nil), w...).lowpass(freq)
	for i := range w {
		out[i] = w[i] + gain*(w[i]-low[i])
	}
	return out
}

// Yankı gecikmeleri (sn). Birbirinin katı olmamaları çınlamayı önler; iki
// kanalda farklı olmaları sesi çevreye yayar.
var echoes = [2][6]float64{
	{0.0437, 0.0533, 0.0617, 0.0719, 0.0811, 0.0907},
	{0.0461, 0.0509, 0.0641, 0.0697, 0.0839, 0.0883},
}

// stadium kesintisiz, yavaşça sönen stat yankısı ekler.
func (w Wave) stadium(ch int, wet float64) Wave {
	const tail = 1.1 // yankının 60 dB sönme süresi (sn)
	sum := make(Wave, len(w))
	for _, sec := range echoes[ch] {
		line := make(Wave, int(sec*Rate))
		feedback, damp := math.Pow(10, -3*sec/tail), 0.0
		for i, x := range w {
			at := i % len(line)
			y := line[at]
			damp += 0.35 * (y - damp) // hava tizleri daha çabuk yutar
			line[at] = x + feedback*damp
			sum[i] += y
		}
	}
	for _, sec := range []float64{0.0051, 0.0127} { // yankıları birbirine karıştır
		line := make(Wave, int(sec*Rate))
		for i, x := range sum {
			at := i % len(line)
			y := line[at] - 0.6*x
			line[at] = x + 0.6*y
			sum[i] = y
		}
	}
	return mix(w, 1, sum, wet/float64(len(echoes[ch])))
}

// compress zayıf anları yükseltip sesi level ortalama gücüne yaklaştırır.
// Tepe değeri tavandayken sesi daha gür duyurmanın yolu budur.
func (s Stereo) compress(level float64) Stereo {
	s.normalize(1)
	k := 1 - math.Exp(-1/(0.06*Rate)) // ortalama ~60 ms içinde izlenir
	power := level * level / 4
	for i := range s[0] {
		l, r := s[0][i], s[1][i]
		power += k * ((l*l+r*r)/2 - power)
		gain := math.Pow(level/math.Sqrt(power+1e-4), 0.5) // kısmen: canlılık kalsın
		for _, w := range s {                              // tanh tepeleri sertçe kesmek yerine yuvarlar
			w[i] = 0.93 * math.Tanh(w[i]*gain)
		}
	}
	return s
}

// blep testere dalgasının sıçramasını yumuşatır; yoksa metalik parazit oluşur.
func blep(phase, step float64) float64 {
	if phase < step {
		x := phase / step
		return 2*x - x*x - 1
	}
	if phase > 1-step {
		x := (phase - 1) / step
		return x*x + 2*x + 1
	}
	return 0
}

// chant tribünün hep birlikte söylediği "GOOOL!" kelimesidir.
func chant() Stereo {
	// Öndeki üç ses kelimeyi birlikte ve net söyler, arkadakiler dağınıktır.
	crowd := append([]person{
		{freq: 310, size: 1.12, stretch: 1, gain: 0.85, rough: 0.16, free: 0.03},
		{freq: 262, size: 1.07, stretch: 1.01, late: 0.012, gain: 0.55, pan: -0.45, rough: 0.26, free: 0.04},
		{freq: 385, size: 1.20, stretch: 0.99, late: 0.020, gain: 0.50, pan: 0.45, rough: 0.08, free: 0.04},
	}, people(9, 15, 0.8, 0.14, 0.3)...)
	out := shout(goool, 3, 9, crowd).normalize(1)
	// G'nin patlaması: dil damaktan ayrılırken çıkan çok kısa "k" benzeri ses.
	for _, w := range out {
		for i, v := range slap(0.03, 1300, 0.007, 13) {
			w[i+int(0.055*Rate)] += 0.22 * v
		}
	}
	return out.each(func(ch int, w Wave) Wave {
		return w.bright(1100, 4).bright(1800, 4).stadium(ch, 0.9)
	}).compress(0.68).each(func(_ int, w Wave) Wave { return w.fade(0.002, 1) })
}
