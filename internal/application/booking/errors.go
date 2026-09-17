package bookingapp

import (
	"fmt"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// Erreurs APPLICATIVES (et non de domaine) : l'absence d'un agregat en base
// n'est pas une violation de regle metier, c'est un probleme d'orchestration /
// de ressource introuvable. Elles vivent donc dans application, pas dans
// domain.

type BookingNotFoundError struct {
	BookingID booking.BookingID
}

func (e BookingNotFoundError) Error() string {
	return fmt.Sprintf("reservation introuvable : %s", e.BookingID)
}

type ResourceNotFoundError struct {
	ResourceID booking.ResourceID
}

func (e ResourceNotFoundError) Error() string {
	return fmt.Sprintf("ressource introuvable : %s", e.ResourceID)
}
