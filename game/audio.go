package game

import (
	"bytes"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"

	"futbol/sim"
	"futbol/sound"
	"futbol/team"
)

const (
	blipVolume   = 0.5
	crowdCalm    = 0.1  // top orta sahadayken tribün
	crowdExcited = 0.15 // top kaleye yaklaşınca eklenen
)

// speaker oyunun seslerini çalar. nil speaker sessizdir.
type speaker struct {
	ctx     *audio.Context
	clips   map[sim.EventKind][]byte
	groan   []byte
	move    []byte
	accept  []byte
	cheers  [team.ItemCount][]byte // tezahürata ses katan eşyalar
	voices  []byte                 // tezahüratın insan sesi
	claps   []byte
	chants  []*audio.Player // süren tezahürat
	crowd   *audio.Player
	crowdAt float64 // uğultunun o anki ses düzeyi
	muted   bool

	// Ayarlardaki ses düzeyleri, 0..1.
	crowdGain, effectGain float64
}

func newSpeaker() *speaker {
	s := &speaker{
		ctx:        audio.NewContext(sound.Rate),
		crowdGain:  1,
		effectGain: 1,
		clips: map[sim.EventKind][]byte{
			sim.EvWhistle:     sound.Whistle(0.35).PCM(),
			sim.EvHalfWhistle: sound.Whistle(0.2, 0.75).PCM(),
			sim.EvFullWhistle: sound.Whistle(0.2, 0.2, 1.0).PCM(),
			sim.EvKick:        sound.Kick().PCM(),
			sim.EvLunge:       sound.Lunge().PCM(),
			sim.EvSteal:       sound.Steal().PCM(),
			sim.EvSave:        sound.Save().PCM(),
			sim.EvBlock:       sound.Block().PCM(),
			sim.EvPost:        sound.Post().PCM(),
			sim.EvWall:        sound.Wall().PCM(),
			sim.EvGoal:        sound.Cheer().PCM(),
			sim.EvBonk:        sound.Bonk().PCM(),
			sim.EvSplat:       sound.Splat().PCM(),
			sim.EvSlip:        sound.Slip().PCM(),
			sim.EvTrick:       sound.Boing().PCM(),
			sim.EvInvade:      sound.Whistle(0.1, 0.1, 0.1, 0.25).PCM(),
			sim.EvCard:        sound.Whistle(0.15, 0.5).PCM(),
			sim.EvSub:         sound.Whistle(0.12).PCM(),
			sim.EvBark:        sound.Bark().PCM(),
			sim.EvMeow:        sound.Meow().PCM(),
		},
		groan:  sound.Groan().PCM(),
		move:   sound.Blip(520).PCM(),
		accept: sound.Blip(780).PCM(),
		voices: sound.Chant().PCM(),
		claps:  sound.Claps().PCM(),
		cheers: [team.ItemCount][]byte{team.Drum: sound.Drum().PCM(), team.Snare: sound.Snare().PCM(), team.Whistle: sound.FanWhistle().PCM()},
	}
	loop := sound.Ambience().PCM()
	crowd, err := s.ctx.NewPlayerF32(audio.NewInfiniteLoopF32(bytes.NewReader(loop), int64(len(loop))))
	if err != nil {
		log.Printf("tribün sesi açılamadı: %v", err)
		return s
	}
	s.crowd = crowd
	s.crowd.SetVolume(0)
	s.crowd.Play()
	return s
}

// play sesi çalar ve durdurulabilsin diye oynatıcıyı döndürür; sessizse nil.
func (s *speaker) play(clip []byte, volume float64) *audio.Player {
	if s == nil || s.muted {
		return nil
	}
	p := s.ctx.NewPlayerF32FromBytes(clip)
	p.SetVolume(min(1, volume))
	p.Play()
	return p
}

func (s *speaker) blipMove() {
	if s != nil {
		s.play(s.move, blipVolume*s.effectGain)
	}
}

func (s *speaker) blipAccept() {
	if s != nil {
		s.play(s.accept, blipVolume*s.effectGain)
	}
}

// eventSound bir olayın sesini ve seviyesini seçer. conceded, golün insan
// oyuncunun kalesine girdiğini belirtir. Ses testi ekranı da bunu kullanır.
func (s *speaker) eventSound(e sim.Event, conceded bool) (clip []byte, volume float64) {
	clip, volume = s.clips[e.Kind], 0.8
	switch e.Kind {
	case sim.EvWhistle, sim.EvHalfWhistle, sim.EvFullWhistle:
		volume = 0.5
	case sim.EvLunge:
		volume = 0.35
	case sim.EvBonk, sim.EvTrick:
		volume = 0.55
	case sim.EvCard:
		volume = 0.5
	case sim.EvBark:
		volume = 0.6
	case sim.EvSplat, sim.EvSlip, sim.EvInvade, sim.EvSub, sim.EvMeow:
		volume = 0.4
	case sim.EvKick, sim.EvWall, sim.EvPost, sim.EvSave, sim.EvBlock:
		volume = 0.15 + 0.8*e.Power // sert vuruş daha gür
	case sim.EvGoal:
		volume = 1 // maçın en gür sesi
		if conceded {
			clip = s.groan
		}
	}
	if e.Kind == sim.EvGoal {
		return clip, volume * s.crowdGain
	}
	return clip, volume * s.effectGain
}

// match son karede olan olayları seslendirir. conceded, son golün bu ekranın
// başındaki tek oyuncuya atıldığını bildirir; iki kişilik maçta her gol
// birinin sevincidir.
func (s *speaker) match(m *sim.Match, conceded bool) {
	if s == nil {
		return
	}
	for _, e := range m.Events {
		s.play(s.eventSound(e, conceded))
	}
}

// Tezahürat seslerinin düzeyleri.
const (
	voiceVolume   = 0.42 // en önde insan sesi
	clapVolume    = 0.4
	drumVolume    = 0.42
	snareVolume   = 0.3
	whistleVolume = 0.16
	chantCrowd    = 0.05 // tezahüratta uğultuya eklenen; çoğu sözleri örter
)

// chant tezahüratı başlatır; song değilse yalnızca davulcular çalar, alkış
// eşlik eder. Davul, trampet ve düdük ancak tribünde varsa duyulur.
func (s *speaker) chant(gear [team.ItemCount]bool, song bool) {
	if s == nil {
		return
	}
	s.stopChant()
	add := func(clip []byte, volume float64) {
		if p := s.play(clip, volume*s.crowdGain); p != nil {
			s.chants = append(s.chants, p)
		}
	}
	if song {
		add(s.voices, voiceVolume)
	}
	add(s.claps, clapVolume)
	if gear[team.Drum] {
		add(s.cheers[team.Drum], drumVolume)
	}
	if gear[team.Snare] {
		add(s.cheers[team.Snare], snareVolume)
	}
	if gear[team.Whistle] && song {
		add(s.cheers[team.Whistle], whistleVolume)
	}
}

func (s *speaker) stopChant() {
	if s == nil {
		return
	}
	for _, p := range s.chants {
		p.Close()
	}
	s.chants = nil
}

// pauseChant duraklatınca tezahüratı da durdurur, devam edince sürdürür.
func (s *speaker) pauseChant(paused bool) {
	if s == nil {
		return
	}
	for _, p := range s.chants {
		if paused {
			p.Pause()
		} else {
			p.Play()
		}
	}
}

// ambience tribünü duruma göre yumuşakça açıp kısar.
func (s *speaker) ambience(g *Game) {
	if s == nil || s.crowd == nil {
		return
	}
	target := 0.0
	switch {
	case s.muted || !ebiten.IsFocused():
	case g.screen == menuScreen:
		target = 0.08
	case g.screen != matchScreen && g.screen != soundScreen && g.crowd.chant > 0:
		target = crowdCalm + chantCrowd
	case g.screen != matchScreen && g.screen != soundScreen:
		target = crowdCalm
	case g.screen == soundScreen:
		target = g.test.crowd
	case g.paused && !g.net.live:
		target = 0.04
	default:
		// Top kaleye yaklaştıkça tribün heyecanlanır.
		near := math.Abs(g.match.Ball.Pos.X-sim.FieldW/2) / (sim.FieldW / 2)
		if g.match.Phase == sim.Entrance {
			near = 0.75
		}
		target = crowdCalm + crowdExcited*min(1, near*near)
		if g.crowd.chant > 0 {
			target += chantCrowd
		}
	}
	target *= s.crowdGain
	s.crowdAt += (target - s.crowdAt) * 0.04
	if s.muted {
		s.crowdAt = 0
	}
	s.crowd.SetVolume(s.crowdAt)
}

func (s *speaker) toggleMute() {
	if s != nil {
		if s.muted = !s.muted; s.muted {
			s.stopChant()
		}
	}
}
