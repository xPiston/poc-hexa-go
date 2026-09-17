package booking

import "time"

// CancellationPolicy : au-dela du seuil, annulation libre ; en-deca,
// annulation AVEC PENALITE.
//
// On encapsule la regle "24h" dans un type configurable plutot que de la
// coder en dur, pour deux raisons :
//   - Reutilisabilite : un cabinet medical voudra 48h, un pret de materiel 2h.
//   - Testabilite : on injecte une politique deterministe dans les tests.
type CancellationPolicy struct {
	PenaltyThresholdMinutes int
}

func NewCancellationPolicy(thresholdHours int) CancellationPolicy {
	return CancellationPolicy{PenaltyThresholdMinutes: thresholdHours * 60}
}

// DefaultCancellationPolicy : penalite si annulation a moins de 24h.
func DefaultCancellationPolicy() CancellationPolicy {
	return NewCancellationPolicy(24)
}

// AppliesPenalty : une penalite s'applique si le creneau debute dans MOINS
// que le seuil.
func (p CancellationPolicy) AppliesPenalty(slot TimeSlot, now time.Time) bool {
	return slot.MinutesUntilStart(now) < p.PenaltyThresholdMinutes
}
