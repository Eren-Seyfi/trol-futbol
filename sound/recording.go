package sound

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

// Gerçek tribün kayıtları (kamu malı). Kaynaklar: assets/KAYNAK.md
var (
	//go:embed assets/gol.ogg
	cheerOgg []byte
	//go:embed assets/yenen_gol.ogg
	groanOgg []byte
	//go:embed assets/tribun.ogg
	ambienceOgg []byte
	//go:embed assets/tezahurat.ogg
	chantOgg []byte
)

// Stereo sol ve sağ kanaldır.
type Stereo [2]Wave

// Mono iki kanalın ortalamasıdır.
func (s Stereo) Mono() Wave { return mix(s[0], 0.5, s[1], 0.5) }

// PCM sesi Ebitengine'in beklediği biçime çevirir: 32 bit float, stereo.
func (s Stereo) PCM() []byte {
	b := make([]byte, 0, len(s[0])*8)
	for i := range s[0] {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(s[0][i])))
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(s[1][i])))
	}
	return b
}

// decode gömülü bir Ogg kaydını açar.
func decode(ogg []byte) (Stereo, error) {
	stream, err := vorbis.DecodeF32(bytes.NewReader(ogg))
	if err != nil {
		return Stereo{}, err
	}
	if r := stream.SampleRate(); r != Rate {
		return Stereo{}, fmt.Errorf("örnekleme hızı %d, %d olmalı", r, Rate)
	}
	raw, err := io.ReadAll(stream)
	if err != nil {
		return Stereo{}, err
	}
	n := len(raw) / 8
	s := Stereo{make(Wave, n), make(Wave, n)}
	for i := range n {
		for ch := range s {
			s[ch][i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[i*8+ch*4:])))
		}
	}
	return s, nil
}

// mustDecode programa gömülü kayıtlar içindir: bozuksa hata derlemededir.
func mustDecode(ogg []byte) Stereo {
	s, err := decode(ogg)
	if err != nil {
		panic("gömülü ses kaydı açılamadı: " + err.Error())
	}
	return s
}

// loop sondaki over saniyeyi başa karıştırarak sesi dikişsiz döngü yapar.
func (w Wave) loop(over float64) Wave {
	f := int(over * Rate)
	n := len(w) - f
	out := append(Wave(nil), w[:n]...)
	for i := range f { // eşit güçlü geçiş: ortada ses çökmez
		t := float64(i) / float64(f)
		out[i] = w[i]*math.Sqrt(t) + w[n+i]*math.Sqrt(1-t)
	}
	return out
}

// gooolLevel kaydın altındaki "GOOOL!" bağırışının seviyesidir: 0 hiç
// duyulmaz, 1 kayıt kadar gürdür.
const gooolLevel = 0.4

// gooolRoom "GOOOL!" sürerken kaydın ne kadar kısılacağıdır (0.2 = yüzde 20).
// Sözcük böylece fazla yükseltilmeden öne çıkar.
const gooolRoom = 0.2

// Cheer gerçek bir maçtaki gol anıdır; altında hafifçe "GOOOL!" duyulur.
func Cheer() Stereo {
	return mustDecode(cheerOgg).dip(gooolRoom, 1.5, 0.6).under(chant(), gooolLevel)
}

// dip başı amount oranında kısar; hold saniyesinden sonra ses back saniyede
// yumuşakça eski düzeyine döner.
func (s Stereo) dip(amount, hold, back float64) Stereo {
	for _, w := range s {
		for i := range w {
			k := min(1, max(0, (float64(i)/Rate-hold)/back))
			w[i] *= 1 - amount*(1-k*k*(3-2*k))
		}
	}
	return s
}

// under other sesini gain seviyesinde s'nin altına karıştırır.
func (s Stereo) under(other Stereo, gain float64) Stereo {
	for ch, w := range s {
		for i := range min(len(w), len(other[ch])) {
			w[i] = soften(w[i] + gain*other[ch][i])
		}
	}
	return s
}

// soften yalnızca knee üstündeki tepeleri yuvarlar; gerisine dokunmaz.
func soften(v float64) float64 {
	const knee, top = 0.75, 0.94
	if a := math.Abs(v); a > knee {
		return math.Copysign(knee+(top-knee)*math.Tanh((a-knee)/(top-knee)), v)
	}
	return v
}

// Groan tribünün kısa hayal kırıklığı tepkisidir; gol yiyince çalar.
func Groan() Stereo { return mustDecode(groanOgg) }

// Chant gerçek taraftarların ChantLength süren tezahüratıdır; vuruşları
// Claps ve Drum ile aynı anlara denk gelir.
func Chant() Stereo { return mustDecode(chantOgg) }

// Ambience dikişsiz döngüye alınabilen gerçek tezahürattır.
func Ambience() Stereo {
	s := mustDecode(ambienceOgg)
	return Stereo{s[0].loop(2), s[1].loop(2)}
}
