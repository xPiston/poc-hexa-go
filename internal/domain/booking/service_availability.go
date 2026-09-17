package booking

// SlotAvailabilityChecker decide si un creneau est disponible sur une ressource.
//
// POURQUOI un service et pas une methode de l'entite ?
//   - La disponibilite depend de PLUSIEURS reservations (les autres bookings
//     de la ressource), pas d'un seul agregat. Cette logique n'appartient
//     donc a aucune entite en particulier : c'est un "Domain Service" au sens
//     DDD.
//   - Il reste PUR : on lui passe les reservations existantes (fournies par
//     le repository cote application), il ne va rien chercher lui-meme.
//
// Regle : disponible si le nombre de reservations CONFIRMEES qui chevauchent
// le creneau est strictement inferieur a la capacite de la ressource.
type SlotAvailabilityChecker struct{}

func NewSlotAvailabilityChecker() *SlotAvailabilityChecker {
	return &SlotAvailabilityChecker{}
}

func (c *SlotAvailabilityChecker) IsAvailable(resource *Resource, slot TimeSlot, existingBookings []*Booking) bool {
	return c.confirmedOverlapCount(slot, existingBookings) < resource.Capacity()
}

func (c *SlotAvailabilityChecker) confirmedOverlapCount(slot TimeSlot, existingBookings []*Booking) int {
	count := 0
	for _, b := range existingBookings {
		if b.Status() == StatusConfirmed && b.Slot().Overlaps(slot) {
			count++
		}
	}
	return count
}
