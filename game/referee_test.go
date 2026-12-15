package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"futbol/sim"
)

func TestBenchIsClickedToSubstitute(t *testing.T) {
	g := newGame()
	g.view = fit(1280, 720)
	g.startMatch()
	for g.match.Phase != sim.Playing || g.match.Owner == g.match.Controlled[sim.Home] {
		g.step([2]sim.Input{{Shoot: g.ticks%2 == 0}})
		g.ticks++
	}
	i := g.match.Controlled[sim.Home]
	before := g.card(&g.match.Players[i])
	g.clickOn(g.benchButton(sim.Home))
	in := g.readInputs()
	if !in[0].Sub || in[1].Sub {
		t.Fatal("kulübeye basmak oyuncu değiştirmedi")
	}
	g.step(in)
	if after := g.card(&g.match.Players[i]); g.match.Reserves(sim.Home) != sim.BenchSize-1 || after == before && after.Name != "" {
		t.Errorf("%s yerine %s girdi", before.Name, after.Name)
	}
	if len(g.benches()) != 1 {
		t.Error("rakibin kulübesine basılabiliyor")
	}
	if g.paused = true; g.benches() != nil {
		t.Error("duraklatınca kulübe açık kaldı")
	}
	checkButtons(t, "kulübeler", []button{g.benchButton(sim.Home), g.benchButton(sim.Away)})
}

func TestPadAndTouchInputsKeepSubstitution(t *testing.T) {
	if !merge(sim.Input{}, sim.Input{Sub: true}).Sub {
		t.Error("birleştirmede değişiklik kayboldu")
	}
	g := newGame()
	g.startMatch()
	g.set.Speed = 0 // yavaş oyunda atlanan karede basılan tuş beklemeli
	g.pace = 0
	g.play([2]sim.Input{{Sub: true}})
	if !g.subbed[0] {
		t.Error("atlanan karedeki değişiklik unutuldu")
	}
}

// Kart, köpek ve kedi görünen bir maç uçtan uca çizilebilmeli.
func TestRefereeAndPetsDraw(t *testing.T) {
	screen := ebiten.NewImage(1280, 720)
	cards, dogs, cats, scored := 0, 0, 0, 0
	for range 6 {
		g := newGame()
		g.view = fit(1280, 720)
		g.set.Rules.Crazy, g.set.Rules.Seconds = true, 200
		g.startMatch()
		for i := 0; g.match.Phase != sim.FullTime; i++ {
			g.step([2]sim.Input{{Trick: i%90 == 0}})
			m := g.match
			fresh := m.Ref.Show > 1.69 || i%300 == 0
			if m.Ref.Show > 0 {
				cards++
			}
			if m.Runners[sim.DogSlot].Kind != sim.NoRunner {
				dogs++
			}
			if m.Runners[sim.CatSlot].Kind != sim.NoRunner {
				cats++
			}
			if m.Phase == sim.GoalScored && m.DogHasBall() {
				if scored++; g.scorer != "KÖPEK" {
					t.Fatalf("köpeğin golü %q adına yazıldı", g.scorer)
				}
			}
			if fresh {
				g.Draw(screen)
			}
		}
	}
	if cards == 0 || dogs == 0 || cats == 0 || scored == 0 {
		t.Errorf("kart %d, köpek %d, kedi %d, köpek golü %d", cards, dogs, cats, scored)
	}
}
