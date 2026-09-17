package booking

import "sort"

// WaitlistPromotionService choisit et promeut la prochaine reservation en
// liste d'attente lorsqu'une place se libere sur une ressource.
//
// Politique : "premier arrive, premier servi" -> on trie les demandes en
// attente par date de demande, et on promeut la premiere qui :
//  1. chevauche le creneau libere,
//  2. tient dans la capacite desormais disponible.
//
// Le service MUTE l'agregat promu (il appelle PromoteFromWaitlist) mais ne
// declenche AUCUN effet de bord technique (pas de notification, pas de save).
// La notification et la persistance sont orchestrees par le use case : le
// domaine reste pur.
type WaitlistPromotionService struct {
	availability *SlotAvailabilityChecker
}

func NewWaitlistPromotionService(availability *SlotAvailabilityChecker) *WaitlistPromotionService {
	return &WaitlistPromotionService{availability: availability}
}

// PromoteNext renvoie la reservation promue (deja passee en CONFIRMEE), ou
// nil si aucune candidate ne peut etre promue.
//
//   - confirmedBookings : reservations confirmees restantes sur la ressource
//   - waitlistedBookings : demandes EN_ATTENTE en liste d'attente
func (s *WaitlistPromotionService) PromoteNext(resource *Resource, freedSlot TimeSlot, confirmedBookings, waitlistedBookings []*Booking) (*Booking, error) {
	sorted := make([]*Booking, len(waitlistedBookings))
	copy(sorted, waitlistedBookings)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].RequestedAt().Before(sorted[j].RequestedAt())
	})

	for _, candidate := range sorted {
		if !candidate.Slot().Overlaps(freedSlot) {
			continue
		}

		if s.availability.IsAvailable(resource, candidate.Slot(), confirmedBookings) {
			if err := candidate.PromoteFromWaitlist(); err != nil {
				return nil, err
			}
			return candidate, nil
		}
	}

	return nil, nil
}
