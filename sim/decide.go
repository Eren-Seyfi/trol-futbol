package sim

// Decision topu süren yapay zekâ oyuncusunun seçimidir.
type Decision int

const (
	Dribble Decision = iota
	Pass
	Shoot
)

// Situation topu süren oyuncunun o anki durumunun özetidir.
type Situation struct {
	GoalDist float64 // rakip kaleye uzaklık (saha boyu 1120)
	ShotOpen float64 // 0..1, şut yolu ne kadar açık (kaleci sayılmaz)
	Pressure float64 // en yakın rakibin uzaklığı
	PassOpen float64 // 0..1, en iyi pas hattı ne kadar açık; seçenek yoksa 0
	PassGain float64 // o pas topu kaleye ne kadar yaklaştırır (eksi: geri pas)
}

// Decide takımın karakterini belirler: sabırlı mı, şutör mü, pasör mü?
// Düşünme aralığı dolduğunda (zorluğa göre 0,16-0,5 sn) çağrılır.
func Decide(s Situation) Decision {
	switch {
	case s.GoalDist < 330 && s.ShotOpen > 0.5:
		return Shoot
	case s.Pressure < 75 && s.PassOpen > 0.5:
		return Pass
	case s.PassOpen > 0.8 && s.PassGain > 140:
		return Pass
	}
	return Dribble
}
