package bookingapp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	bookingapp "github.com/xPiston/poc-hexa-go/internal/application/booking"
	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func TestCreateBooking_CreatesPendingBookingWhenSlotAvailable(t *testing.T) {
	s := newScenario("")
	resourceID := s.withResource(1)
	ctx := context.Background()

	result, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(),
		AttendeeID: booking.NewAttendeeID().String(),
		StartsAt:   "2026-07-05T10:00:00Z",
		EndsAt:     "2026-07-05T11:00:00Z",
	})

	require.NoError(t, err)
	assert.Equal(t, string(booking.StatusPending), result.Status)
	assert.False(t, result.Waitlisted)

	id, err := booking.ParseBookingID(result.BookingID)
	require.NoError(t, err)
	stored, err := s.Bookings.OfID(ctx, id)
	require.NoError(t, err)
	assert.NotNil(t, stored)
}

func TestCreateBooking_RejectsPastSlot(t *testing.T) {
	s := newScenario("")
	resourceID := s.withResource(1)

	_, err := s.Create.Handle(context.Background(), booking.CreateBookingCommand{
		ResourceID: resourceID.String(),
		AttendeeID: booking.NewAttendeeID().String(),
		StartsAt:   "2026-07-01T10:00:00Z",
		EndsAt:     "2026-07-01T11:00:00Z",
	})

	assert.ErrorAs(t, err, &booking.BookingInThePastError{})
}

func TestCreateBooking_OverlappingWithoutWaitlistOptIn(t *testing.T) {
	s := newScenario("")
	resourceID := s.withResource(1)
	ctx := context.Background()

	// 1ere reservation confirmee occupe la capacite.
	first, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z",
	})
	require.NoError(t, err)
	_, err = s.Confirm.Handle(ctx, booking.ConfirmBookingCommand{BookingID: first.BookingID})
	require.NoError(t, err)

	// 2eme sur un creneau chevauchant, sans opt-in liste d'attente.
	_, err = s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:30:00Z", EndsAt: "2026-07-05T11:30:00Z",
	})

	assert.ErrorAs(t, err, &booking.OverlappingBookingError{})
}

func TestCreateBooking_JoinsWaitlistWhenFullAndOptedIn(t *testing.T) {
	s := newScenario("")
	resourceID := s.withResource(1)
	ctx := context.Background()

	first, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z",
	})
	require.NoError(t, err)
	_, err = s.Confirm.Handle(ctx, booking.ConfirmBookingCommand{BookingID: first.BookingID})
	require.NoError(t, err)

	second, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:30:00Z", EndsAt: "2026-07-05T11:30:00Z", JoinWaitlistIfFull: true,
	})

	require.NoError(t, err)
	assert.True(t, second.Waitlisted)
	assert.Equal(t, string(booking.StatusPending), second.Status)
}

func TestCreateBooking_RejectsUnknownResource(t *testing.T) {
	s := newScenario("")

	_, err := s.Create.Handle(context.Background(), booking.CreateBookingCommand{
		ResourceID: booking.NewResourceID().String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z",
	})

	assert.ErrorAs(t, err, &bookingapp.ResourceNotFoundError{})
}
