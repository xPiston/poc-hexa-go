package booking_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func at(value string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", value)
	if err != nil {
		panic(err)
	}
	return t.UTC()
}

func slot(t *testing.T, start, end string) booking.TimeSlot {
	t.Helper()
	s, err := booking.NewTimeSlot(at(start), at(end))
	require.NoError(t, err)
	return s
}

func newBooking(t *testing.T, start, end, requestedAt string, waitlisted bool) *booking.Booking {
	t.Helper()
	return booking.RequestBooking(
		booking.NewBookingID(),
		booking.NewResourceID(),
		booking.NewAttendeeID(),
		slot(t, start, end),
		at(requestedAt),
		waitlisted,
	)
}

func TestBooking_NewBookingStartsPending(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	assert.Equal(t, booking.StatusPending, b.Status())
}

func TestBooking_NominalLifecycle(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)

	require.NoError(t, b.Confirm())
	assert.Equal(t, booking.StatusConfirmed, b.Status())

	require.NoError(t, b.Complete())
	assert.Equal(t, booking.StatusCompleted, b.Status())
}

func TestBooking_PendingCanExpire(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	require.NoError(t, b.Expire())
	assert.Equal(t, booking.StatusExpired, b.Status())
}

func TestBooking_CancellingMoreThan24hBeforeIsFree(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	require.NoError(t, b.Confirm())

	require.NoError(t, b.Cancel(booking.DefaultCancellationPolicy(), at("2026-07-08 10:00")))
	assert.Equal(t, booking.StatusCancelled, b.Status())
}

func TestBooking_CancellingWithin24hIncursPenalty(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	require.NoError(t, b.Confirm())

	require.NoError(t, b.Cancel(booking.DefaultCancellationPolicy(), at("2026-07-09 20:00")))
	assert.Equal(t, booking.StatusCancelledWithPenalty, b.Status())
}

func TestBooking_CannotCancelPastSlot(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	require.NoError(t, b.Confirm())

	err := b.Cancel(booking.DefaultCancellationPolicy(), at("2026-07-10 12:00"))
	assert.ErrorAs(t, err, &booking.CannotCancelBookingError{})
}

func TestBooking_ForbiddenTransition_CompletePending(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	// EN_ATTENTE -> TERMINEE est interdit.
	err := b.Complete()
	assert.ErrorAs(t, err, &booking.InvalidBookingTransitionError{})
}

func TestBooking_ForbiddenTransition_CancelPending(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	// EN_ATTENTE -> ANNULEE est interdit (l'annulation part de CONFIRMEE).
	err := b.Cancel(booking.DefaultCancellationPolicy(), at("2026-07-08 10:00"))
	assert.ErrorAs(t, err, &booking.InvalidBookingTransitionError{})
}

func TestBooking_CannotReconfirmCompleted(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	require.NoError(t, b.Confirm())
	require.NoError(t, b.Complete())

	err := b.Confirm()
	assert.ErrorAs(t, err, &booking.InvalidBookingTransitionError{})
}

func TestBooking_WaitlistedCanBePromoted(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", true)
	require.NoError(t, b.PromoteFromWaitlist())
	assert.Equal(t, booking.StatusConfirmed, b.Status())
}

func TestBooking_NonWaitlistedCannotBePromoted(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	err := b.PromoteFromWaitlist()
	assert.ErrorAs(t, err, &booking.NotWaitlistedError{})
}

func TestBooking_ExpirabilityDependsOnPendingStatusAndDelay(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	// 15 min de delai : a 09:20 c'est expirable, a 09:10 non.
	assert.True(t, b.IsExpirable(at("2026-07-01 09:20"), 15))
	assert.False(t, b.IsExpirable(at("2026-07-01 09:10"), 15))
}

func TestBooking_ConfirmedIsNeverExpirable(t *testing.T) {
	b := newBooking(t, "2026-07-10 10:00", "2026-07-10 11:00", "2026-07-01 09:00", false)
	require.NoError(t, b.Confirm())
	assert.False(t, b.IsExpirable(at("2026-07-01 12:00"), 15))
}
