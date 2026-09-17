package bookingapp

import (
	"context"
	"time"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// ExpirePendingBookingsHandler traite la transition EN_ATTENTE -> EXPIREE.
//
// Declenche par un adapter entrant NON-HTTP : la commande CLI
// `booking:expire-pending`, planifiee par le scheduler. Meme coeur, adapter
// different : c'est la preuve "un use case / plusieurs adapters entrants".
type ExpirePendingBookingsHandler struct {
	bookings    booking.BookingRepository
	clock       booking.Clock
	constraints booking.BookingConstraints
}

func NewExpirePendingBookingsHandler(bookings booking.BookingRepository, clock booking.Clock, constraints booking.BookingConstraints) *ExpirePendingBookingsHandler {
	return &ExpirePendingBookingsHandler{bookings: bookings, clock: clock, constraints: constraints}
}

func (h *ExpirePendingBookingsHandler) Handle(ctx context.Context) (booking.ExpirationResult, error) {
	now := h.clock.Now()
	threshold := now.Add(-time.Duration(h.constraints.PendingExpirationMinutes) * time.Minute)

	candidates, err := h.bookings.PendingRequestedBefore(ctx, threshold)
	if err != nil {
		return booking.ExpirationResult{}, err
	}

	expired := 0
	for _, b := range candidates {
		if b.IsExpirable(now, h.constraints.PendingExpirationMinutes) {
			if err := b.Expire(); err != nil {
				return booking.ExpirationResult{}, err
			}
			if err := h.bookings.Save(ctx, b); err != nil {
				return booking.ExpirationResult{}, err
			}
			expired++
		}
	}

	return booking.ExpirationResult{ExpiredCount: expired}, nil
}
