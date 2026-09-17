package bookingapp

import (
	"context"
	"time"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// CancelBookingHandler compose un autre use case : apres une annulation
// reussie, il declenche automatiquement la promotion de la liste d'attente
// via le PORT ENTRANT PromoteFromWaitlistUseCase (et non le handler concret)
// -> les use cases se composent par leurs interfaces, exactement comme les
// adapters.
type CancelBookingHandler struct {
	bookings            booking.BookingRepository
	promoteFromWaitlist booking.PromoteFromWaitlistUseCase
	clock               booking.Clock
	policy              booking.CancellationPolicy
}

func NewCancelBookingHandler(bookings booking.BookingRepository, promoteFromWaitlist booking.PromoteFromWaitlistUseCase, clock booking.Clock, policy booking.CancellationPolicy) *CancelBookingHandler {
	return &CancelBookingHandler{bookings: bookings, promoteFromWaitlist: promoteFromWaitlist, clock: clock, policy: policy}
}

func (h *CancelBookingHandler) Handle(ctx context.Context, cmd booking.CancelBookingCommand) (booking.CancellationResult, error) {
	now := h.clock.Now()

	bookingID, err := booking.ParseBookingID(cmd.BookingID)
	if err != nil {
		return booking.CancellationResult{}, err
	}

	b, err := h.bookings.OfID(ctx, bookingID)
	if err != nil {
		return booking.CancellationResult{}, err
	}
	if b == nil {
		return booking.CancellationResult{}, BookingNotFoundError{BookingID: bookingID}
	}

	// Peut renvoyer CannotCancelBookingError / InvalidBookingTransitionError.
	if err := b.Cancel(h.policy, now); err != nil {
		return booking.CancellationResult{}, err
	}
	if err := h.bookings.Save(ctx, b); err != nil {
		return booking.CancellationResult{}, err
	}

	// Une place vient de se liberer -> tentative de promotion automatique.
	promotion, err := h.promoteFromWaitlist.Handle(ctx, booking.PromoteFromWaitlistCommand{
		ResourceID: b.ResourceID().String(),
		StartsAt:   b.Slot().Start.Format(time.RFC3339),
		EndsAt:     b.Slot().End.Format(time.RFC3339),
	})
	if err != nil {
		return booking.CancellationResult{}, err
	}

	return booking.CancellationResult{
		BookingID:         b.ID().String(),
		Status:            string(b.Status()),
		PenaltyApplied:    b.Status() == booking.StatusCancelledWithPenalty,
		PromotedBookingID: promotion.PromotedBookingID,
	}, nil
}
