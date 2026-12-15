package team

import (
	"testing"

	"futbol/sim"
)

func TestRivals(t *testing.T) {
	seen, count := map[string]bool{}, [KindCount]int{}
	for _, r := range Rivals {
		if r.Name == "" || seen[r.Name] {
			t.Errorf("ad boş ya da iki kez var: %q", r.Name)
		}
		seen[r.Name] = true
		count[r.Kind]++
		if got, ok := FindRival(r.Name); !ok || got != r {
			t.Errorf("%s bulunamadı", r.Name)
		}
		if r.Kit.Main == r.Kit.Trim || r.Kit.Main == r.Kit.Keeper {
			t.Errorf("%s: formanın renkleri aynı: %+v", r.Name, r.Kit)
		}
		for _, c := range []int{r.Kit.Main, r.Kit.Trim, r.Kit.Keeper} {
			if c < 1 || c >= len(Palette) {
				t.Errorf("%s: %d paletin dışında", r.Name, c)
			}
		}
		for _, a := range []Art{r.Logo, r.Flag} {
			if len(a.Pix) == 0 || len(a.Pix) != a.W*a.H {
				t.Errorf("%s: çizim bozuk", r.Name)
			}
		}
		if r.Real() != (r.Kind != Invented) {
			t.Errorf("%s: gerçek mi belli değil", r.Name)
		}
		if !r.Real() {
			if r.Lineup() != sim.NeutralLineup() {
				t.Errorf("%s nötr oynamıyor", r.Name)
			}
			continue
		}
		names := map[string]bool{}
		for i, c := range r.Cards {
			if c.Name == "" || names[c.Name] || c.ID != 0 {
				t.Errorf("%s: %d. oyuncu %q", r.Name, i, c.Name)
			}
			names[c.Name] = true
			if c.Skin >= Skins || c.Hair >= Hairs || c.Cut >= Cuts {
				t.Errorf("%s: %s görünüşü tabloda yok", r.Name, c.Name)
			}
			if i > 0 && c.Role == Keeper || i == 0 && c.Role != Keeper {
				t.Errorf("%s: %s kalecilikle ilgili yanlış yerde", r.Name, c.Name)
			}
		}
		if s := r.Strength(); s < 78 || s > 93 {
			t.Errorf("%s: güç %d", r.Name, s)
		}
	}
	if count[Clubs] < 8 || count[Nations] < 8 || count[Invented] < 8 || max(count[0], count[1], count[2]) > 12 {
		t.Errorf("takım sayıları %v (ekrana en çok 12 sığar)", count)
	}
}

// Gerçek takımlar zor olsa da ortalama bir kadroyla oynanabilir kalmalı.
func TestRealTeamsArePlayable(t *testing.T) {
	own := New().Lineup()
	for _, name := range []string{"JAPONYA", "REAL MADRID"} {
		r, _ := FindRival(name)
		wins := 0
		for seed := range uint64(30) {
			m := sim.NewMatch(sim.Easy, 0, seed+1)
			m.SetLineup(sim.Home, own)
			m.SetLineup(sim.Away, r.Lineup())
			for m.Phase != sim.FullTime {
				m.Step([2]sim.Input{})
			}
			if m.Score[0] > m.Score[1] {
				wins++
			}
		}
		if wins < 18 {
			t.Errorf("%s kolayda 30 maçın yalnızca %d tanesini verdi", name, wins)
		}
	}
}
