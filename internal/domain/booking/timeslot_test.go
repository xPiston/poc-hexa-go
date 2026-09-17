package booking_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func TestTimeSlot_ComputesDurationInMinutes(t *testing.T) {
	s := slot(t, "2026-07-10 10:00", "2026-07-10 11:30")
	assert.Equal(t, 90, s.DurationMinutes())
}

func TestTimeSlot_RejectsEndBeforeStart(t *testing.T) {
	_, err := booking.NewTimeSlot(at("2026-07-10 11:00"), at("2026-07-10 10:00"))
	assert.ErrorAs(t, err, &booking.InvalidTimeSlotError{})
}

func TestTimeSlot_RejectsZeroLengthSlot(t *testing.T) {
	_, err := booking.NewTimeSlot(at("2026-07-10 10:00"), at("2026-07-10 10:00"))
	assert.ErrorAs(t, err, &booking.InvalidTimeSlotError{})
}

func TestTimeSlot_OverlappingSlotsAreDetected(t *testing.T) {
	a := slot(t, "2026-07-10 10:00", "2026-07-10 11:00")
	b := slot(t, "2026-07-10 10:30", "2026-07-10 11:30")

	assert.True(t, a.Overlaps(b))
	assert.True(t, b.Overlaps(a))
}

func TestTimeSlot_AdjacentSlotsDoNotOverlap(t *testing.T) {
	// Intervalle demi-ouvert : 10-11 et 11-12 se touchent mais ne se chevauchent pas.
	a := slot(t, "2026-07-10 10:00", "2026-07-10 11:00")
	b := slot(t, "2026-07-10 11:00", "2026-07-10 12:00")

	assert.False(t, a.Overlaps(b))
}

func TestTimeSlot_DisjointSlotsDoNotOverlap(t *testing.T) {
	a := slot(t, "2026-07-10 10:00", "2026-07-10 11:00")
	b := slot(t, "2026-07-10 14:00", "2026-07-10 15:00")

	assert.False(t, a.Overlaps(b))
}

func TestTimeSlot_KnowsWhenInPast(t *testing.T) {
	s := slot(t, "2026-07-10 10:00", "2026-07-10 11:00")

	assert.True(t, s.IsInPast(at("2026-07-10 10:00").Add(time.Second)))
	assert.False(t, s.IsInPast(at("2026-07-10 10:00").Add(-time.Second)))
}

func TestTimeSlot_MinutesUntilStartIsNegativeOnceStarted(t *testing.T) {
	s := slot(t, "2026-07-10 10:00", "2026-07-10 11:00")

	assert.Equal(t, 60, s.MinutesUntilStart(at("2026-07-10 09:00")))
	assert.Equal(t, -30, s.MinutesUntilStart(at("2026-07-10 10:30")))
}
