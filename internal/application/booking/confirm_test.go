package bookingapp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func TestConfirmBooking_ConfirmsPendingBooking(t *testing.T) {
	s := newScenario("")
	resourceID := s.withResource(1)
	ctx := context.Background()

	created, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z",
	})
	require.NoError(t, err)

	confirmed, err := s.Confirm.Handle(ctx, booking.ConfirmBookingCommand{BookingID: created.BookingID})
	require.NoError(t, err)
	assert.Equal(t, string(booking.StatusConfirmed), confirmed.Status)
}

func TestConfirmBooking_PreventsConfirmingWhenConcurrentWonTheSlot(t *testing.T) {
	s := newScenario("")
	resourceID := s.withResource(1)
	ctx := context.Background()

	// Deux "holds" EN_ATTENTE sur le meme creneau (autorise : un hold ne
	// consomme pas la capacite).
	alice, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z",
	})
	require.NoError(t, err)
	bob, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z", JoinWaitlistIfFull: true,
	})
	require.NoError(t, err)

	// Alice confirme en premier -> OK.
	_, err = s.Confirm.Handle(ctx, booking.ConfirmBookingCommand{BookingID: alice.BookingID})
	require.NoError(t, err)

	// Bob tente de confirmer -> capacite deja prise.
	_, err = s.Confirm.Handle(ctx, booking.ConfirmBookingCommand{BookingID: bob.BookingID})
	assert.ErrorAs(t, err, &booking.OverlappingBookingError{})
}
