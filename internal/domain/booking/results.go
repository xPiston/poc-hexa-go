package booking

// Resultats neutres des use cases. On expose des scalaires (et non l'entite
// Booking) pour que la couche de presentation ne depende JAMAIS de l'agregat
// interne.

type BookingResult struct {
	BookingID  string
	Status     string
	Waitlisted bool
}

func NewBookingResult(b *Booking) BookingResult {
	return BookingResult{
		BookingID:  b.ID().String(),
		Status:     string(b.Status()),
		Waitlisted: b.IsWaitlisted(),
	}
}

type CancellationResult struct {
	BookingID         string
	Status            string
	PenaltyApplied    bool
	PromotedBookingID *string
}

type ExpirationResult struct {
	ExpiredCount int
}

type PromotionResult struct {
	PromotedBookingID *string
}

func (r PromotionResult) SomebodyWasPromoted() bool {
	return r.PromotedBookingID != nil
}
