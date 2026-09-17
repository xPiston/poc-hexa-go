package booking

import "time"

// TimeSlot est un creneau horaire : un intervalle [Start, End[ immuable.
//
// POURQUOI un type dedie et pas deux time.Time balades ?
//   - L'invariant "End > Start" est garanti a la construction (NewTimeSlot) :
//     un TimeSlot invalide ne peut jamais exister.
//   - La logique de chevauchement (Overlaps) vit AVEC la donnee, pas eparpillee
//     dans des services. C'est le principe "Tell, don't ask".
//
// Convention d'intervalle : demi-ouvert [Start, End[. Deux creneaux qui se
// touchent (10h-11h et 11h-12h) NE se chevauchent PAS.
//
// Les champs sont exportes (contrairement a Booking/Resource) car TimeSlot
// est une pure valeur immuable sans invariant a proteger APRES construction :
// il n'existe aucune methode qui pourrait le faire muter.
type TimeSlot struct {
	Start time.Time
	End   time.Time
}

// NewTimeSlot construit un TimeSlot en validant End > Start.
func NewTimeSlot(start, end time.Time) (TimeSlot, error) {
	if !end.After(start) {
		return TimeSlot{}, InvalidTimeSlotError{Start: start, End: end}
	}
	return TimeSlot{Start: start, End: end}, nil
}

func (s TimeSlot) DurationMinutes() int {
	return int(s.End.Sub(s.Start).Minutes())
}

// Overlaps applique le chevauchement demi-ouvert :
// [10,11[ et [11,12[ -> false. [10,11[ et [10:30,11:30[ -> true.
func (s TimeSlot) Overlaps(other TimeSlot) bool {
	return s.Start.Before(other.End) && other.Start.Before(s.End)
}

func (s TimeSlot) IsInPast(now time.Time) bool {
	return s.Start.Before(now)
}

func (s TimeSlot) HasEndedBy(now time.Time) bool {
	return !s.End.After(now)
}

// MinutesUntilStart retourne le nombre de minutes entre "maintenant" et le
// debut du creneau (negatif si le creneau a deja commence).
func (s TimeSlot) MinutesUntilStart(now time.Time) int {
	return int(s.Start.Sub(now).Minutes())
}

func (s TimeSlot) Equal(other TimeSlot) bool {
	return s.Start.Equal(other.Start) && s.End.Equal(other.End)
}
