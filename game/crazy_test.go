package game

import (
	"encoding/json"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"futbol/sim"
)

func TestCrazyIsChosenInSetup(t *testing.T) {
	g := newGame()
	g.accept()
	g.clickSetup(setupCrazy)
	if !g.set.Rules.Crazy || g.setup.note == "" {
		t.Fatal("düğme trol modunu açmadı")
	}
	g.clickSetup(setupSave)
	g.clickSetup(setupList) // varsayılan sakindir
	if g.set.Rules.Crazy {
		t.Error("varsayılan ayar trol")
	}
	g.clickSetup(setupList + 1)
	g.clickSetup(setupStart)
	if !g.match.Rules.Crazy || g.screen != matchScreen {
		t.Error("kayıtlı trol ayarıyla maç başlamadı")
	}
}

// Koca bir trol maçı çizilebilmeli; yazılar birikmemeli.
func TestCrazyMatchDraws(t *testing.T) {
	g := newGame()
	g.view = fit(1280, 720)
	g.set.Rules.Crazy, g.set.Rules.Seconds, g.set.Speed = true, 60, 1
	g.startMatch()
	screen := ebiten.NewImage(1280, 720)
	words, alarms, items, runners := 0, 0, 0, 0
	for i := 0; g.match.Phase != sim.FullTime; i++ {
		g.step([2]sim.Input{{Trick: i%200 == 0}})
		words = max(words, len(g.crazy.pops))
		if g.crazy.alarm > 0 {
			alarms++
		}
		if g.match.Items[0].Kind != sim.NoItem {
			items++
		}
		if g.match.Runners[0].Kind != sim.NoRunner {
			runners++
		}
		if i%40 == 0 {
			g.Draw(screen)
		}
	}
	if words == 0 || words > 20 || alarms == 0 || items == 0 || runners == 0 {
		t.Errorf("yazı %d, uyarı %d, eşya %d, koşan %d", words, alarms, items, runners)
	}
	if g.startMatch(); len(g.crazy.pops) != 0 || g.crazy.alarm != 0 {
		t.Error("yeni maç eskisinin yazılarıyla başladı")
	}
}

func TestFansShowTheirMood(t *testing.T) {
	g := newGame()
	count := func(mood float64) (shown int, kinds [emojiCount]int) {
		for g.ticks = range 600 {
			for seat := range 20 {
				if e, size := g.crowd.feel(g, mood, seat*977); size > 0 {
					shown++
					kinds[e]++
				}
			}
		}
		return
	}
	calm, _ := count(0)
	happy, joy := count(0.9)
	angry, rage := count(-0.9)
	if calm == 0 || happy < 2*calm || angry < 2*calm {
		t.Errorf("sakin %d, mutlu %d, kızgın %d", calm, happy, angry)
	}
	if joy[emojiAngry]+joy[emojiCry] > 0 || rage[emojiHappy]+rage[emojiLaugh]+rage[emojiLove] > 0 || rage[emojiAngry] == 0 {
		t.Errorf("duygular karıştı: mutlu %v, kızgın %v", joy, rage)
	}
}

func TestTrickButtonOnlyInCrazyMatches(t *testing.T) {
	p := newTouch()
	b := p.controls(phone)
	if b[touchTrick].r != 0 {
		t.Fatal("hile düğmesi normal maçta duruyor")
	}
	f := []finger{{id: 1, x: b[touchTrick].x, y: b[touchTrick].y}}
	if p.feed(f, phone); p.read().Trick {
		t.Error("görünmeyen düğmeye basıldı")
	}
	p = newTouch()
	p.tricks = true
	if p.feed(f, phone); !p.read().Trick {
		t.Error("hile düğmesi çalışmıyor")
	}
	if p.feed(f, phone); p.read().Trick {
		t.Error("basılı tutmak hileyi tekrarladı")
	}
}

// Eski ayar dosyasında beş kontrol vardı ve çubuk sondaydı.
func TestOldControlSpotsSurvive(t *testing.T) {
	var s settings
	old := `{"Spots":[{"X":0.1,"Y":0.2},{"X":0,"Y":0},{"X":0,"Y":0},{"X":0,"Y":0},{"X":0.7,"Y":0.8}]}`
	if err := json.Unmarshal([]byte(old), &s); err != nil {
		t.Fatal(err)
	}
	if s.Spots[touchShoot] != (spot{0.1, 0.2}) || s.Spots[touchStick] != (spot{0.7, 0.8}) || s.Spots[touchTrick] != (spot{}) {
		t.Errorf("yerler kaydı: %+v", s.Spots)
	}
	data, _ := json.Marshal(s)
	var again settings
	if err := json.Unmarshal(data, &again); err != nil || again.Spots != s.Spots {
		t.Errorf("yeni biçim geri okunmadı: %+v %v", again.Spots, err)
	}
}

// Sahaya kimin girdiği yazıyla duyurulur ve takımı doğru söylenir.
func TestGuestIsAnnouncedWithItsTeam(t *testing.T) {
	g := newGame()
	g.set.Rules.Crazy = true
	g.startMatch()
	g.sides[sim.Away].name = "RAKİP"
	g.match.Runners[sim.DogSlot] = sim.Runner{Kind: sim.StrayDog, Team: sim.Away}
	g.updateCrazy()
	if g.crazy.alert != "RAKİP KÖPEĞİ SAHADA!" || g.crazy.by != sim.Away || g.crazy.alarm == 0 {
		t.Errorf("duyuru yanlış: %q", g.crazy.alert)
	}
	g.crazy.alarm = 0
	if g.updateCrazy(); g.crazy.alarm != 0 {
		t.Error("aynı misafir yeniden duyuruldu")
	}
}

func TestBothStandsHavePets(t *testing.T) {
	for _, side := range []int{-1, 1} {
		dogs, cats := 0, 0
		for r := range standRows {
			for n := 1; n <= 24; n++ {
				if k, ok := petSeat(side*n, r); !ok {
				} else if seatPets[k-kindPet].dog {
					dogs++
				} else {
					cats++
				}
			}
		}
		if dogs < 2 || cats < 2 {
			t.Errorf("%d yanında %d köpek, %d kedi var", side, dogs, cats)
		}
	}
}

// Misafirler bir karede geri dönmemeli, dururken de yön değiştirmemeli.
func TestGuestsTurnSmoothly(t *testing.T) {
	g := newGame()
	g.set.Rules.Crazy = true
	g.startMatch()
	r := &g.match.Runners[sim.FanSlot]
	*r = sim.Runner{Kind: sim.Invader, Vel: sim.Vec{X: 200}}
	g.updateCrazy()
	r.Vel = sim.Vec{X: -200, Y: 1}
	g.updateCrazy()
	if f := g.crazy.looks[sim.FanSlot]; f.X < 0.9 {
		t.Fatalf("bir karede döndü: %v", f)
	}
	for range 30 {
		g.updateCrazy()
	}
	if f := g.crazy.looks[sim.FanSlot]; f.X > -0.99 {
		t.Errorf("yarım saniyede dönemedi: %v", f)
	}
	r.Vel = sim.Vec{Y: 5}
	if g.updateCrazy(); g.crazy.looks[sim.FanSlot].X > -0.99 {
		t.Error("dururken döndü")
	}
}
