package sim

import "testing"

// Tanıtım anlattığı şeyi göstermeli: her tekrarda olay gerçekleşir.
func TestDemosShowWhatTheyPromise(t *testing.T) {
	for _, kind := range Picks() {
		d := NewDemo(kind)
		down, wide, seen := false, false, false
		steps := 0
		for ; d.Loop < 2 && steps < 60*30; steps++ {
			d.Step()
			me, foe := &d.Players[d.me], &d.Players[d.foe]
			down = down || me.Down > 0
			wide = wide || foe.Down > 0
			switch kind {
			case DogComes:
				seen = seen || d.Phase == GoalScored && d.DogHasBall()
			case CatComes:
				seen = seen || d.Runners[CatSlot].kickCD > 0 && me.Stun > 0
			case FansInvade:
				// Yakalanma da görünmeli: pencerede anlatılıyor.
				off := d.Runners[0].Pos.Sub(d.Focus)
				seen = seen || down && d.Runners[0].Caught && max(off.X, -off.X) < d.Width/2 && max(off.Y, -off.Y) < d.Width*0.27
			case Tricks:
				seen = seen || wide && me.dodge > 0 && foe.Stun > 0
			default:
				seen = down && wide == (ItemStats[kind].Reach >= 1.4 && !ItemStats[kind].Slick)
			}
			view := Vec{d.Width / 2, d.Width * 0.27}
			if off := me.Pos.Sub(d.Focus); d.Phase == Playing && max(off.X, -off.X) > view.X || d.Phase == Playing && max(off.Y, -off.Y) > view.Y {
				t.Errorf("%d: oyuncu görüntüden çıktı: %v (%.1f sn)", kind, off, d.age)
				break
			}
		}
		if !seen || d.Loop < 2 {
			t.Errorf("%d numaralı tanıtım olayı göstermiyor (düştü %v, yanındaki %v, %d tekrar)", kind, down, wide, d.Loop)
		}
	}
}
