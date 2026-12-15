package sim

// EventKind maçta o karede olan, duyulabilir bir olaydır.
type EventKind int

const (
	EvWhistle     EventKind = iota // santra
	EvHalfWhistle                  // devre sonu
	EvFullWhistle                  // maç sonu
	EvKick
	EvLunge // top kapma hamlesi
	EvSteal // top kapıldı
	EvSave  // kaleci topu tuttu veya çeldi
	EvBlock // sert top oyuncudan sekti
	EvPost
	EvWall
	EvGoal
	EvBonk     // trol modu: birine eşya, tekme ya da taraftar çarptı
	EvSplat    // domates ya da yumurta patladı
	EvSlip     // muz kabuğuna basıldı
	EvTrick    // çalım
	EvInvade   // taraftar sahaya girdi
	EvCard     // hakem kart gösterdi; Power 0.5 sarı, 1 kırmızı
	EvSub      // yedek oyuna girdi
	EvBark     // köpek sahaya girdi ya da topu kaptı
	EvMeow     // kedi sahaya girdi ya da birini oyaladı
	EventKinds = iota
)

// Event olayın türünü ve sertliğini (0..1) taşır.
type Event struct {
	Kind  EventKind
	Power float64
}

const minImpact = 90.0 // bundan yavaş çarpmalar duyulmaz

func (m *Match) emit(k EventKind, power float64) {
	m.Events = append(m.Events, Event{k, clamp(power, 0, 1)})
}

// emitImpact çarpma hızı yeterliyse olay bildirir.
func (m *Match) emitImpact(k EventKind, speed float64) {
	if speed > minImpact {
		m.emit(k, speed/shotMax)
	}
}
