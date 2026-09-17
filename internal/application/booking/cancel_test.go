package bookingapp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func aConfirmedBooking(t *testing.T, now, start, end string) (*scenario, string) {
	t.Helper()
	s := newScenario(now)
	resourceID := s.withResource(1)
	ctx := context.Background()

	created, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: start, EndsAt: end,
	})
	require.NoError(t, err)
	_, err = s.Confirm.Handle(ctx, booking.ConfirmBookingCommand{BookingID: created.BookingID})
	require.NoError(t, err)

	return s, created.BookingID
}

func TestCancelBooking_FreeMoreThan24hBeforeSlot(t *testing.T) {
	// now = 2 jours avant le creneau -> annulation libre.
	s, bookingID := aConfirmedBooking(t, "2026-07-03 09:00", "2026-07-05T10:00:00Z", "2026-07-05T11:00:00Z")

	result, err := s.Cancel.Handle(context.Background(), booking.CancelBookingCommand{BookingID: bookingID})

	require.NoError(t, err)
	assert.Equal(t, string(booking.StatusCancelled), result.Status)
	assert.False(t, result.PenaltyApplied)
}

func TestCancelBooking_PenaltyWithin24hOfSlot(t *testing.T) {
	// now = quelques heures avant le creneau -> penalite.
	s, bookingID := aConfirmedBooking(t, "2026-07-05 08:00", "2026-07-05T10:00:00Z", "2026-07-05T11:00:00Z")

	result, err := s.Cancel.Handle(context.Background(), booking.CancelBookingCommand{BookingID: bookingID})

	require.NoError(t, err)
	assert.Equal(t, string(booking.StatusCancelledWithPenalty), result.Status)
	assert.True(t, result.PenaltyApplied)
}

func TestCancelBooking_ForbidsCancellingPastSlot(t *testing.T) {
	s, bookingID := aConfirmedBooking(t, "2026-07-03 09:00", "2026-07-05T10:00:00Z", "2026-07-05T11:00:00Z")

	// Le temps passe : on est maintenant apres la fin du creneau.
	s.Clock.SetTo(at("2026-07-05 12:00"))

	_, err := s.Cancel.Handle(context.Background(), booking.CancelBookingCommand{BookingID: bookingID})
	assert.ErrorAs(t, err, &booking.CannotCancelBookingError{})
}

func TestCancelBooking_AutomaticallyPromotesAndNotifiesWaitlist(t *testing.T) {
	s := newScenario("2026-07-03 09:00")
	resourceID := s.withResource(1)
	ctx := context.Background()

	// Alice reserve et confirme.
	alice, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z",
	})
	require.NoError(t, err)
	_, err = s.Confirm.Handle(ctx, booking.ConfirmBookingCommand{BookingID: alice.BookingID})
	require.NoError(t, err)

	// Bob s'inscrit en liste d'attente sur un creneau chevauchant.
	bob, err := s.Create.Handle(ctx, booking.CreateBookingCommand{
		ResourceID: resourceID.String(), AttendeeID: booking.NewAttendeeID().String(),
		StartsAt: "2026-07-05T10:00:00Z", EndsAt: "2026-07-05T11:00:00Z", JoinWaitlistIfFull: true,
	})
	require.NoError(t, err)
	assert.True(t, bob.Waitlisted)

	// Alice annule -> Bob doit etre promu et notifie.
	result, err := s.Cancel.Handle(ctx, booking.CancelBookingCommand{BookingID: alice.BookingID})
	require.NoError(t, err)

	require.NotNil(t, result.PromotedBookingID)
	assert.Equal(t, bob.BookingID, *result.PromotedBookingID)
	assert.Contains(t, s.Notifier.Promotions(), bob.BookingID)

	promotedID, err := booking.ParseBookingID(bob.BookingID)
	require.NoError(t, err)
	promoted, err := s.Bookings.OfID(ctx, promotedID)
	require.NoError(t, err)
	assert.Equal(t, booking.StatusConfirmed, promoted.Status())
}
