package sound

import (
	"math"
	"math/cmplx"
)

func fft(a []complex128) {
	n := len(a)
	if n == 1 {
		return
	}
	even, odd := make([]complex128, n/2), make([]complex128, n/2)
	for i := range even {
		even[i], odd[i] = a[2*i], a[2*i+1]
	}
	fft(even)
	fft(odd)
	for k := range even {
		t := cmplx.Rect(1, -2*math.Pi*float64(k)/float64(n)) * odd[k]
		a[k], a[k+n/2] = even[k]+t, even[k]-t
	}
}

// hiss sesin ne kadar "cızırtılı" olduğunu ölçer. high: 2 kHz üstündeki enerji
// oranı. flat: insan sesinin bulunduğu 150-1200 Hz'te spektrum düzlüğü (beyaz
// gürültüde ~0.56, saf tonda ~0); gür pencereler daha ağır basar.
func hiss(w Wave) (high, flat float64) {
	const n = 8192
	var total, above, band float64
	for at := 0; at+n <= len(w); at += n {
		a := make([]complex128, n)
		for i := range a {
			hann := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/n)
			a[i] = complex(w[at+i]*hann, 0)
		}
		fft(a)
		var logSum, sum, bins float64
		for k := 1; k < n/2; k++ {
			p := real(a[k])*real(a[k]) + imag(a[k])*imag(a[k]) + 1e-12
			f := float64(k) * Rate / n
			total += p
			if f > 2000 {
				above += p
			}
			if f >= 150 && f <= 1200 {
				logSum, sum, bins = logSum+math.Log(p), sum+p, bins+1
			}
		}
		flat += math.Exp(logSum/bins) * bins
		band += sum
	}
	return above / total, flat / band
}
