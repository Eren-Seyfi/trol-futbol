package game

import (
	"testing"

	"futbol/sim"
	"futbol/team"
)

// Yeni bir olay eklenip ses testine konmazsa burada yakalanır.
func TestEverySoundIsListed(t *testing.T) {
	clips := map[sim.EventKind][]byte{}
	for k := sim.EvWhistle; k < sim.EventKinds; k++ {
		clips[k] = []byte{byte(k) + 1}
	}
	s := &speaker{crowdGain: 1, effectGain: 1, clips: clips, groan: []byte{100}, move: []byte{101}, accept: []byte{102}, claps: []byte{103}, voices: []byte{106}}
	s.cheers[team.Drum], s.cheers[team.Whistle] = []byte{104}, []byte{105}
	if last := soundRows()[min(testRows, len(testSounds))-1]; last.y+last.h > soundButtons(false, ui{true, 1.3})[soundBack].y {
		t.Error("satırlar alttaki düğmelerin üstüne taşıyor")
	}
	if len(testSounds) > 3*testRows {
		t.Error("satırlar üç sütuna sığmıyor")
	}
	s.cheers[team.Snare] = []byte{107}
	heard := map[byte]bool{}
	for _, row := range testSounds {
		if row.crowd > 0 {
			continue
		}
		clip, volume := row.clip(s)
		if len(clip) == 0 || volume <= 0 || volume > 1 {
			t.Errorf("%s: ses yok ya da seviye hatalı (%v)", row.name, volume)
			continue
		}
		heard[clip[0]] = true
	}
	if want := len(clips) + 8; len(heard) != want {
		t.Errorf("listede %d farklı ses var, %d olmalı", len(heard), want)
	}
}
