package bookingapp_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func TestExpirePendingBookings_ExpiresStaleAndKeepsFresh(t *testing.T) {
	// Delai d'expiration par defaut : 15 min.
	s := newScenario("2026-07-03 09:00")
	resourceID := s.withResource(1)
	ctx := context.Background()

	// Un hold cree a 09:00.
	stale, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z",
	})
	require.NoError(t, err)

	// On avance l'horloge de 20 min -> le hold devient expirable.
	s.Clock.Advance(20 * time.Minute)

	// Un second hold cree "maintenant" (09:20) ne doit PAS expirer.
	fresh, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-06T10:00:00Z", EndsAt: "2026-07-06T11:00:00Z",
	})
	require.NoError(t, err)

	result, err := s.Expire.Handle(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, result.ExpiredCount)

	staleID, _ := booking.ParseBookingID(stale.BookingID)
	freshID, _ := booking.ParseBookingID(fresh.BookingID)
	staleBooking, err := s.Bookings.OfID(ctx, staleID)
	require.NoError(t, err)
	freshBooking, err := s.Bookings.OfID(ctx, freshID)
	require.NoError(t, err)

	assert.Equal(t, booking.StatusExpired, staleBooking.Status())
	assert.Equal(t, booking.StatusPending, freshBooking.Status())
}

func TestExpirePendingBookings_DoesNotExpireConfirmed(t *testing.T) {
	s := newScenario("2026-07-03 09:00")
	resourceID := s.withResource(1)
	ctx := context.Background()

	created, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z",
	})
	require.NoError(t, err)
	_, err = s.Confirm.Handle(ctx, booking.ConfirmBookingCommand{BookingID: created.BookingID})
	require.NoError(t, err)

	s.Clock.Advance(2 * time.Hour)
	result, err := s.Expire.Handle(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, result.ExpiredCount)

	id, _ := booking.ParseBookingID(created.BookingID)
	b, err := s.Bookings.OfID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, booking.StatusConfirmed, b.Status())
}
