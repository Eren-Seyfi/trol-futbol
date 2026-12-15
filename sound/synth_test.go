package sound

import (
	"math"
	"testing"
)

func TestWavesAreClean(t *testing.T) {
	for name, w := range map[string]Wave{
		"kick": Kick(), "block": Block(), "save": Save(), "wall": Wall(), "lunge": Lunge(),
		"steal": Steal(), "post": Post(), "whistle": Whistle(0.2, 0.6), "cheer": Cheer().Mono(),
		"bonk": Bonk(), "splat": Splat(), "slip": Slip(), "boing": Boing(), "bark": Bark(), "meow": Meow(), "groan": Groan().Mono(), "blip": Blip(600), "claps": Claps(), "drum": Drum(), "fanwhistle": FanWhistle(), "ambience": Ambience().Mono(),
	} {
		peak := 0.0
		for _, v := range w {
			if math.IsNaN(v) {
				t.Fatalf("%s: NaN", name)
			}
			peak = max(peak, math.Abs(v))
		}
		if peak > 0.95 || peak < 0.2 {
			t.Errorf("%s: tepe değeri %v", name, peak)
		}
		if name != "ambience" && (math.Abs(w[0]) > 0.02 || math.Abs(w[len(w)-1]) > 0.02) {
			t.Errorf("%s: başı veya sonu sessiz değil, tık sesi çıkar", name)
		}
		if len(w.PCM()) != len(w)*8 {
			t.Errorf("%s: PCM boyutu yanlış", name)
		}
	}
}

// Döngünün birleşme yeri, dalganın içindeki adımlardan daha sert olmamalı.
func TestAmbienceLoopsSeamlessly(t *testing.T) {
	w := Ambience().Mono()
	biggest := 0.0
	for i := 1; i < len(w); i++ {
		biggest = max(biggest, math.Abs(w[i]-w[i-1]))
	}
	if seam := math.Abs(w[0] - w[len(w)-1]); seam > biggest {
		t.Fatalf("dikiş %v, en büyük adım %v", seam, biggest)
	}
	rms := func(w Wave) float64 {
		s := 0.0
		for _, v := range w {
			s += v * v
		}
		return math.Sqrt(s / float64(len(w)))
	}
	if a, b := rms(w[:Rate]), rms(w[len(w)-Rate:]); a/b > 1.6 || b/a > 1.6 {
		t.Fatalf("döngü başında ses seviyesi atlıyor: %v / %v", a, b)
	}
}

// Sesler, sinyalsiz televizyon cızırtısına (beyaz gürültü) benzememeli.
func TestNothingSoundsLikeStatic(t *testing.T) {
	if _, flat := hiss(noise(2, 1)); flat < 0.5 {
		t.Fatalf("ölçüm bozuk: beyaz gürültü %v", flat)
	}
	for name, w := range map[string]Wave{
		"ambience": Ambience().Mono(), "cheer": Cheer().Mono(), "groan": Groan().Mono(), "lunge": Lunge(),
		"steal": Steal(), "save": Save(), "kick": Kick(), "block": Block(), "wall": Wall(),
		"bonk": Bonk(), "splat": Splat(), "slip": Slip(), "boing": Boing(), "bark": Bark(), "meow": Meow(), "drum": Drum(), "chant": Chant().Mono(),
	} {
		high, flat := hiss(append(w, newWave(0.2)...))
		t.Logf("%-9s 2 kHz üstü %%%.1f, düzlük %.3f", name, high*100, flat)
		// Düzlük yalnızca süren seslerde anlamlı: kısa bir vuruşun spektrumu
		// doğası gereği düzdür ama cızırtı gibi duyulmaz.
		sustained := len(w) > Rate/2
		if high > 0.05 || sustained && flat > 0.15 {
			t.Errorf("%s cızırtılı: 2 kHz üstü %%%.1f, düzlük %.3f", name, high*100, flat)
		}
	}
}

// Netliği 2 kHz üstü taşır: tamamen yok olursa ses battaniye altından gelir.
func TestShoutsAreNotMuffled(t *testing.T) {
	for name, c := range map[string]struct {
		w    Wave
		high float64
	}{"cheer": {Cheer().Mono(), 0.015}, "groan": {Groan().Mono(), 0.004}, "chant": {Chant().Mono(), 0.01}} {
		if high, _ := hiss(c.w); high < c.high {
			t.Errorf("%s boğuk: 2 kHz üstü yalnızca %%%.2f", name, high*100)
		}
	}
}

// Tribün iki kulağa da eşit güçte gelmeli ama iki kanal aynı olmamalı.
func TestCheerIsWideAndBalanced(t *testing.T) {
	s := Cheer()
	var l, r, both float64
	for i := range s[0] {
		l, r, both = l+s[0][i]*s[0][i], r+s[1][i]*s[1][i], both+s[0][i]*s[1][i]
	}
	if ratio := l / r; ratio < 0.6 || ratio > 1.7 {
		t.Errorf("ses bir yana kaymış: %v", ratio)
	}
	if same := both / math.Sqrt(l*r); same > 0.95 {
		t.Errorf("ses tek noktadan geliyor: benzerlik %v", same)
	}
}

// Gol maçın en gür anıdır: hem ilk patlama hem devamı dolgun olmalı.
func TestCheerIsLoudThroughout(t *testing.T) {
	w := Cheer().Mono()
	for name, span := range map[string][2]float64{"patlama": {0.1, 1.3}, "devamı": {2, 3}} {
		part, sum := w[int(span[0]*Rate):int(span[1]*Rate)], 0.0
		for _, v := range part {
			sum += v * v
		}
		if rms := math.Sqrt(sum / float64(len(part))); rms < 0.2 {
			t.Errorf("%s kısık: ortalama güç %.3f", name, rms)
		}
	}
}

// "GOOOL!" kaydın altında kalmalı ama büsbütün de kaybolmamalı.
func TestGooolSitsUnderTheRecording(t *testing.T) {
	rms := func(w Wave) float64 {
		sum := 0.0
		for _, v := range w[Rate/10 : Rate*13/10] {
			sum += v * v
		}
		return math.Sqrt(sum)
	}
	below := 20 * math.Log10(rms(mustDecode(cheerOgg).dip(gooolRoom, 1.5, 0.6).Mono())/(gooolLevel*rms(chant().Mono())))
	if below < 3 || below > 12 {
		t.Errorf("bağırış kaydın %.1f dB altında, 3-12 olmalı", below)
	}
	t.Logf("%.1f dB altında", below)
}

func TestChantKeepsTimeAndIsNotHarsh(t *testing.T) {
	for name, w := range map[string]Wave{"alkış": Claps(), "davul": Drum(), "trampet": Snare(), "düdük": FanWhistle(), "insan sesi": Chant().Mono()} {
		if len(w) != int(ChantLength*Rate) {
			t.Errorf("%s: uzunluğu farklı, sesler kayar", name)
		}
	}
	for name, w := range map[string]Wave{"alkış": Claps(), "trampet": Snare()} {
		if high, _ := hiss(w); high > 0.09 {
			t.Errorf("%s cızırtılı: 2 kHz üstü %%%.1f", name, high*100)
		}
	}
	if Beat(0) < 0.9 || Beat(claps[1]-0.05) > 0.1 || Beat(claps[1]+0.01) < 0.9 || Beat(ChantLength) != 0 {
		t.Error("vuruşlar alkışla uyuşmuyor")
	}
}

// Sözler vuruşlarla başlamalı: her kalıbın başı, hemen öncesindeki esten
// belirgin biçimde gür olmalı.
func TestVoicesFollowTheBeat(t *testing.T) {
	w := Chant().Mono()
	power := func(from, to float64) float64 {
		sum := 0.0
		for _, v := range w[int(from*Rate):int(to*Rate)] {
			sum += v * v
		}
		return sum / (to - from)
	}
	for bar := range chantBars {
		at := float64(bar) * chantBar
		if voice, rest := power(at+0.05, at+0.2), power(at+chantBar-0.1, at+chantBar); voice < 4*rest {
			t.Errorf("%d. kalıp vuruşa oturmuyor: ses %.3f, es %.3f", bar+1, voice, rest)
		}
	}
}
