package booking

// BookingStatus est la machine a etats de la reservation.
//
//	EN_ATTENTE --> CONFIRMEE --> TERMINEE
//	EN_ATTENTE --> CONFIRMEE --> ANNULEE | ANNULEE_AVEC_PENALITE
//	EN_ATTENTE --> EXPIREE   (si non confirmee a temps)
//
// Les transitions AUTORISEES sont declarees une seule fois, ici. Tout le
// reste est interdit et leve InvalidBookingTransitionError (voir Booking).
type BookingStatus string

const (
	StatusPending              BookingStatus = "EN_ATTENTE"
	StatusConfirmed            BookingStatus = "CONFIRMEE"
	StatusCompleted            BookingStatus = "TERMINEE"
	StatusCancelled            BookingStatus = "ANNULEE"
	StatusCancelledWithPenalty BookingStatus = "ANNULEE_AVEC_PENALITE"
	StatusExpired              BookingStatus = "EXPIREE"
)

// AllowedTransitions retourne les etats atteignables depuis l'etat courant.
func (s BookingStatus) AllowedTransitions() []BookingStatus {
	switch s {
	case StatusPending:
		return []BookingStatus{StatusConfirmed, StatusExpired}
	case StatusConfirmed:
		return []BookingStatus{StatusCompleted, StatusCancelled, StatusCancelledWithPenalty}
	default:
		return nil
	}
}

func (s BookingStatus) CanTransitionTo(target BookingStatus) bool {
	for _, allowed := range s.AllowedTransitions() {
		if allowed == target {
			return true
		}
	}
	return false
}

// IsFinal indique un etat terminal : plus aucune transition possible.
func (s BookingStatus) IsFinal() bool {
	return len(s.AllowedTransitions()) == 0
}

func (s BookingStatus) IsCancelled() bool {
	return s == StatusCancelled || s == StatusCancelledWithPenalty
}
