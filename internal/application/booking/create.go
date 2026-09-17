package bookingapp

import (
	"context"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// CreateBookingHandler orchestre le domaine, il ne contient pas de regle
// metier lui-meme :
//   - il lit le temps via le port Clock (jamais time.Now()) ;
//   - il delegue la validite du creneau a BookingConstraints ;
//   - il delegue la disponibilite a SlotAvailabilityChecker ;
//   - il persiste via le port BookingRepository.
//
// Toutes ses dependances sont des INTERFACES (ports) : il est totalement
// decouple de PostgreSQL, du framework HTTP, du canal de notification, etc.
//
// Regle de creation : une reservation nait EN_ATTENTE (un "hold"). Elle devra
// etre confirmee (ConfirmBookingHandler) sous peine d'expiration
// (ExpirePendingBookingsHandler).
type CreateBookingHandler struct {
	bookings     booking.BookingRepository
	resources    booking.ResourceRepository
	availability *booking.SlotAvailabilityChecker
	clock        booking.Clock
	constraints  booking.BookingConstraints
}

func NewCreateBookingHandler(
	bookings booking.BookingRepository,
	resources booking.ResourceRepository,
	availability *booking.SlotAvailabilityChecker,
	clock booking.Clock,
	constraints booking.BookingConstraints,
) *CreateBookingHandler {
	return &CreateBookingHandler{
		bookings:     bookings,
		resources:    resources,
		availability: availability,
		clock:        clock,
		constraints:  constraints,
	}
}

func (h *CreateBookingHandler) Handle(ctx context.Context, cmd booking.CreateBookingCommand) (booking.BookingResult, error) {
	now := h.clock.Now()

	resourceID, err := booking.ParseResourceID(cmd.ResourceID)
	if err != nil {
		return booking.BookingResult{}, err
	}
	attendeeID, err := booking.ParseAttendeeID(cmd.AttendeeID)
	if err != nil {
		return booking.BookingResult{}, err
	}

	startsAt, err := parseFlexibleTime(cmd.StartsAt)
	if err != nil {
		return booking.BookingResult{}, err
	}
	endsAt, err := parseFlexibleTime(cmd.EndsAt)
	if err != nil {
		return booking.BookingResult{}, err
	}
	slot, err := booking.NewTimeSlot(startsAt, endsAt)
	if err != nil {
		return booking.BookingResult{}, err
	}

	resource, err := h.resources.OfID(ctx, resourceID)
	if err != nil {
		return booking.BookingResult{}, err
	}
	if resource == nil {
		return booking.BookingResult{}, ResourceNotFoundError{ResourceID: resourceID}
	}

	// Invariants de creation (passe, horizon, duree) : peut renvoyer une
	// erreur metier dediee, remontee telle quelle a l'adapter.
	if err := h.constraints.AssertBookable(slot, now); err != nil {
		return booking.BookingResult{}, err
	}

	existing, err := h.bookings.Overlapping(ctx, resourceID, slot)
	if err != nil {
		return booking.BookingResult{}, err
	}
	isAvailable := h.availability.IsAvailable(resource, slot, existing)

	if !isAvailable && !cmd.JoinWaitlistIfFull {
		return booking.BookingResult{}, booking.OverlappingBookingError{ResourceID: resourceID, Slot: slot}
	}

	b := booking.RequestBooking(booking.NewBookingID(), resourceID, attendeeID, slot, now, !isAvailable)

	if err := h.bookings.Save(ctx, b); err != nil {
		return booking.BookingResult{}, err
	}

	return booking.NewBookingResult(b), nil
}
