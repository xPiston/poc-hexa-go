package booking_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func TestBookingStatus_PendingCanOnlyBecomeConfirmedOrExpired(t *testing.T) {
	assert.True(t, booking.StatusPending.CanTransitionTo(booking.StatusConfirmed))
	assert.True(t, booking.StatusPending.CanTransitionTo(booking.StatusExpired))

	assert.False(t, booking.StatusPending.CanTransitionTo(booking.StatusCompleted))
	assert.False(t, booking.StatusPending.CanTransitionTo(booking.StatusCancelled))
}

func TestBookingStatus_ConfirmedCanBeCompletedOrCancelled(t *testing.T) {
	assert.True(t, booking.StatusConfirmed.CanTransitionTo(booking.StatusCompleted))
	assert.True(t, booking.StatusConfirmed.CanTransitionTo(booking.StatusCancelled))
	assert.True(t, booking.StatusConfirmed.CanTransitionTo(booking.StatusCancelledWithPenalty))

	assert.False(t, booking.StatusConfirmed.CanTransitionTo(booking.StatusExpired))
	assert.False(t, booking.StatusConfirmed.CanTransitionTo(booking.StatusPending))
}

func TestBookingStatus_TerminalStatesAllowNoTransition(t *testing.T) {
	for _, status := range []booking.BookingStatus{
		booking.StatusCompleted, booking.StatusCancelled, booking.StatusCancelledWithPenalty, booking.StatusExpired,
	} {
		assert.Truef(t, status.IsFinal(), "%s devrait etre terminal", status)
		assert.Empty(t, status.AllowedTransitions())
	}
}

func TestBookingStatus_CancelledHelper(t *testing.T) {
	assert.True(t, booking.StatusCancelled.IsCancelled())
	assert.True(t, booking.StatusCancelledWithPenalty.IsCancelled())
	assert.False(t, booking.StatusConfirmed.IsCancelled())
}
