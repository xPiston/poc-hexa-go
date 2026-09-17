package booking_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func TestBookingConstraints_ValidSlotPasses(t *testing.T) {
	now := at("2026-07-03 09:00")
	err := booking.DefaultBookingConstraints().AssertBookable(slot(t, "2026-07-05 10:00", "2026-07-05 11:00"), now)
	assert.NoError(t, err)
}

func TestBookingConstraints_RejectsSlotInThePast(t *testing.T) {
	now := at("2026-07-03 09:00")
	err := booking.DefaultBookingConstraints().AssertBookable(slot(t, "2026-07-01 10:00", "2026-07-01 11:00"), now)
	assert.ErrorAs(t, err, &booking.BookingInThePastError{})
}

func TestBookingConstraints_RejectsSlotTooFarInAdvance(t *testing.T) {
	now := at("2026-07-03 09:00")
	// default() autorise 30 jours ; ici +40 jours environ.
	err := booking.DefaultBookingConstraints().AssertBookable(slot(t, "2026-08-15 10:00", "2026-08-15 11:00"), now)
	assert.ErrorAs(t, err, &booking.BookingTooFarInAdvanceError{})
}

func TestBookingConstraints_RejectsSlotShorterThanMinimum(t *testing.T) {
	now := at("2026-07-03 09:00")
	// 10 min < 15 min minimum.
	err := booking.DefaultBookingConstraints().AssertBookable(slot(t, "2026-07-05 10:00", "2026-07-05 10:10"), now)
	assert.ErrorAs(t, err, &booking.InvalidBookingDurationError{})
}

func TestBookingConstraints_RejectsSlotLongerThanMaximum(t *testing.T) {
	now := at("2026-07-03 09:00")
	// 9h > 8h maximum.
	err := booking.DefaultBookingConstraints().AssertBookable(slot(t, "2026-07-05 08:00", "2026-07-05 17:00"), now)
	assert.ErrorAs(t, err, &booking.InvalidBookingDurationError{})
}
