package bookingapp

import (
	"context"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// ConfirmBookingHandler traite la transition EN_ATTENTE -> CONFIRMEE.
//
// La disponibilite est RE-VERIFIEE au moment de la confirmation : une
// creation ne pose qu'un "hold" EN_ATTENTE qui ne consomme pas la capacite.
// Deux personnes peuvent donc tenir le meme creneau ; la premiere qui
// confirme gagne, la seconde recoit OverlappingBookingError. C'est un modele
// optimiste, realiste et entierement teste.
type ConfirmBookingHandler struct {
	bookings     booking.BookingRepository
	resources    booking.ResourceRepository
	availability *booking.SlotAvailabilityChecker
}

func NewConfirmBookingHandler(bookings booking.BookingRepository, resources booking.ResourceRepository, availability *booking.SlotAvailabilityChecker) *ConfirmBookingHandler {
	return &ConfirmBookingHandler{bookings: bookings, resources: resources, availability: availability}
}

func (h *ConfirmBookingHandler) Handle(ctx context.Context, cmd booking.ConfirmBookingCommand) (booking.BookingResult, error) {
	bookingID, err := booking.ParseBookingID(cmd.BookingID)
	if err != nil {
		return booking.BookingResult{}, err
	}

	b, err := h.bookings.OfID(ctx, bookingID)
	if err != nil {
		return booking.BookingResult{}, err
	}
	if b == nil {
		return booking.BookingResult{}, BookingNotFoundError{BookingID: bookingID}
	}

	resource, err := h.resources.OfID(ctx, b.ResourceID())
	if err != nil {
		return booking.BookingResult{}, err
	}
	if resource == nil {
		return booking.BookingResult{}, ResourceNotFoundError{ResourceID: b.ResourceID()}
	}

	// Reservations concurrentes sur le creneau, en excluant la reservation
	// que l'on est justement en train de confirmer.
	overlapping, err := h.bookings.Overlapping(ctx, b.ResourceID(), b.Slot())
	if err != nil {
		return booking.BookingResult{}, err
	}
	others := make([]*booking.Booking, 0, len(overlapping))
	for _, other := range overlapping {
		if other.ID() != bookingID {
			others = append(others, other)
		}
	}

	if !h.availability.IsAvailable(resource, b.Slot(), others) {
		return booking.BookingResult{}, booking.OverlappingBookingError{ResourceID: b.ResourceID(), Slot: b.Slot()}
	}

	if err := b.Confirm(); err != nil {
		return booking.BookingResult{}, err
	}
	if err := h.bookings.Save(ctx, b); err != nil {
		return booking.BookingResult{}, err
	}

	return booking.NewBookingResult(b), nil
}
