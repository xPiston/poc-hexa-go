package booking

import (
	"fmt"
	"time"
)

// DomainError marque les erreurs METIER du domaine.
//
// Pourquoi un type d'erreur dedie plutot qu'un simple errors.New() ?
//   - Une regle metier violee est un evenement EXCEPTIONNEL au sens propre :
//     on ne veut pas que l'appelant puisse "oublier" de tester un code retour.
//   - Le type concret de l'erreur porte l'intention metier (Overlapping,
//     InvalidTransition...), ce qui permet a l'adapter HTTP de faire un
//     type-switch pour choisir le bon code (409, 422...) sans jamais
//     comparer des chaines de caracteres (voir ui/http/errors.go).
type DomainError interface {
	error
	isDomainError()
}

// InvalidIdentifierError est levee quand une chaine n'est pas un UUID v4 valide.
type InvalidIdentifierError struct {
	Type  string
	Value string
}

func (e InvalidIdentifierError) Error() string {
	return fmt.Sprintf("la valeur %q n'est pas un identifiant %s valide (UUID v4 attendu)", e.Value, e.Type)
}
func (InvalidIdentifierError) isDomainError() {}

// InvalidTimeSlotError est levee quand la fin d'un creneau n'est pas
// strictement posterieure a son debut.
type InvalidTimeSlotError struct {
	Start time.Time
	End   time.Time
}

func (e InvalidTimeSlotError) Error() string {
	return fmt.Sprintf(
		"la fin du creneau (%s) doit etre strictement posterieure a son debut (%s)",
		e.End.Format(time.RFC3339), e.Start.Format(time.RFC3339),
	)
}
func (InvalidTimeSlotError) isDomainError() {}

// BookingInThePastError est levee quand on tente de reserver un creneau deja passe.
type BookingInThePastError struct {
	SlotStart time.Time
	Now       time.Time
}

func (e BookingInThePastError) Error() string {
	return fmt.Sprintf(
		"impossible de reserver dans le passe : le creneau debute a %s alors qu'il est %s",
		e.SlotStart.Format(time.RFC3339), e.Now.Format(time.RFC3339),
	)
}
func (BookingInThePastError) isDomainError() {}

// BookingTooFarInAdvanceError est levee quand le creneau depasse l'horizon autorise.
type BookingTooFarInAdvanceError struct {
	SlotStart    time.Time
	MaxDaysAhead int
}

func (e BookingTooFarInAdvanceError) Error() string {
	return fmt.Sprintf(
		"impossible de reserver a plus de %d jour(s) : le creneau debute a %s",
		e.MaxDaysAhead, e.SlotStart.Format(time.RFC3339),
	)
}
func (BookingTooFarInAdvanceError) isDomainError() {}

// InvalidBookingDurationError est levee quand la duree du creneau est hors bornes.
type InvalidBookingDurationError struct {
	ActualMinutes int
	LimitMinutes  int
	TooShort      bool // false => trop longue
}

func (e InvalidBookingDurationError) Error() string {
	if e.TooShort {
		return fmt.Sprintf("duree de reservation trop courte : %d min (minimum %d min)", e.ActualMinutes, e.LimitMinutes)
	}
	return fmt.Sprintf("duree de reservation trop longue : %d min (maximum %d min)", e.ActualMinutes, e.LimitMinutes)
}
func (InvalidBookingDurationError) isDomainError() {}

// InvalidBookingTransitionError est le coeur de la machine a etats : toute
// transition non autorisee explicitement leve cette erreur.
type InvalidBookingTransitionError struct {
	From BookingStatus
	To   BookingStatus
}

func (e InvalidBookingTransitionError) Error() string {
	return fmt.Sprintf("transition interdite : %s -> %s", e.From, e.To)
}
func (InvalidBookingTransitionError) isDomainError() {}

// CannotCancelBookingError est levee quand le creneau est deja passe ou termine.
type CannotCancelBookingError struct {
	BookingID BookingID
}

func (e CannotCancelBookingError) Error() string {
	return fmt.Sprintf("impossible d'annuler la reservation %s : son creneau est deja passe ou termine", e.BookingID)
}
func (CannotCancelBookingError) isDomainError() {}

// NotWaitlistedError est levee quand on tente de promouvoir une reservation
// qui n'etait pas en liste d'attente.
type NotWaitlistedError struct {
	BookingID BookingID
}

func (e NotWaitlistedError) Error() string {
	return fmt.Sprintf("la reservation %s n'est pas en liste d'attente : elle ne peut pas etre promue", e.BookingID)
}
func (NotWaitlistedError) isDomainError() {}

// OverlappingBookingError signale que la ressource n'a plus de capacite
// disponible sur le creneau demande. C'est le signal qui declenche la
// proposition de LISTE D'ATTENTE cote application.
type OverlappingBookingError struct {
	ResourceID ResourceID
	Slot       TimeSlot
}

func (e OverlappingBookingError) Error() string {
	return fmt.Sprintf(
		"la ressource %s est complete sur le creneau %s -> %s",
		e.ResourceID, e.Slot.Start.Format(time.RFC3339), e.Slot.End.Format(time.RFC3339),
	)
}
func (OverlappingBookingError) isDomainError() {}
