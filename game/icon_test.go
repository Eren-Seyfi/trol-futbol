package game

import (
	"strings"
	"testing"
)

func TestIconsRender(t *testing.T) {
	files, err := iconFiles.ReadDir("ikon")
	if err != nil {
		t.Fatal(err)
	}
	// İkinci ölçüde çizgi de ikonla birlikte kalınlaşmalı: dolu alanın
	// resme oranı boyuttan bağımsızdır.
	for _, f := range files {
		n, i := f.Name(), loadIcon(strings.TrimSuffix(f.Name(), ".svg"))
		var cover [2]float64
		for k, px := range []int{24, 96} {
			img, err := i.raster(px)
			if err != nil {
				t.Fatalf("%s: %v", n, err)
			}
			for p := 0; p < len(img.Pix); p += 4 {
				if img.Pix[p] != img.Pix[p+3] {
					t.Fatalf("%s beyaz değil", n)
				}
				cover[k] += float64(img.Pix[p+3]) / 255 / float64(px*px)
			}
		}
		if cover[0] < 0.05 || cover[0] > 0.6 || cover[1] < cover[0]*0.9 || cover[1] > cover[0]*1.1 {
			t.Errorf("%s: 24 pikselde %.3f, 96 pikselde %.3f dolu", n, cover[0], cover[1])
		}
	}
}
