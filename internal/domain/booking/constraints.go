package booking

import "time"

// BookingConstraints regroupe les regles de VALIDITE d'un creneau a la
// reservation en un seul type parametrable (au lieu de constantes disseminees).
//
//   - duree minimale / maximale
//   - horizon maximal de reservation (X jours a l'avance)
//   - delai d'expiration d'une reservation restee EN_ATTENTE
//
// AssertBookable applique le principe fail-fast : la premiere regle violee
// renvoie son erreur metier dediee. On ne renvoie pas une liste d'erreurs ici
// car c'est un invariant de domaine, pas une validation de formulaire (ca,
// c'est le role de l'adapter HTTP).
type BookingConstraints struct {
	MinDurationMinutes       int
	MaxDurationMinutes       int
	MaxDaysAhead             int
	PendingExpirationMinutes int
}

// DefaultBookingConstraints : valeurs par defaut du POC (15 min a 8h, 30 jours
// a l'avance, expiration des reservations non confirmees au bout de 15 min).
func DefaultBookingConstraints() BookingConstraints {
	return BookingConstraints{
		MinDurationMinutes:       15,
		MaxDurationMinutes:       8 * 60,
		MaxDaysAhead:             30,
		PendingExpirationMinutes: 15,
	}
}

func (c BookingConstraints) AssertBookable(slot TimeSlot, now time.Time) error {
	if slot.IsInPast(now) {
		return BookingInThePastError{SlotStart: slot.Start, Now: now}
	}

	latestStart := now.AddDate(0, 0, c.MaxDaysAhead)
	if slot.Start.After(latestStart) {
		return BookingTooFarInAdvanceError{SlotStart: slot.Start, MaxDaysAhead: c.MaxDaysAhead}
	}

	duration := slot.DurationMinutes()
	if duration < c.MinDurationMinutes {
		return InvalidBookingDurationError{ActualMinutes: duration, LimitMinutes: c.MinDurationMinutes, TooShort: true}
	}
	if duration > c.MaxDurationMinutes {
		return InvalidBookingDurationError{ActualMinutes: duration, LimitMinutes: c.MaxDurationMinutes, TooShort: false}
	}

	return nil
}
