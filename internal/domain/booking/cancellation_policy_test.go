package booking_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func slotStartingAt(t *testing.T, start string) booking.TimeSlot {
	t.Helper()
	s := at(start)
	ts, err := booking.NewTimeSlot(s, s.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func TestCancellationPolicy_NoPenaltyWellBeforeThreshold(t *testing.T) {
	policy := booking.DefaultCancellationPolicy() // 24h
	s := slotStartingAt(t, "2026-07-10 10:00")
	now := at("2026-07-08 10:00") // 48h avant

	assert.False(t, policy.AppliesPenalty(s, now))
}

func TestCancellationPolicy_PenaltyWithinThreshold(t *testing.T) {
	policy := booking.DefaultCancellationPolicy() // 24h
	s := slotStartingAt(t, "2026-07-10 10:00")
	now := at("2026-07-09 20:00") // 14h avant

	assert.True(t, policy.AppliesPenalty(s, now))
}

func TestCancellationPolicy_BoundaryExactlyAtThresholdHasNoPenalty(t *testing.T) {
	policy := booking.NewCancellationPolicy(24)
	s := slotStartingAt(t, "2026-07-10 10:00")
	now := at("2026-07-09 10:00") // pile 24h avant

	// minutesUntilStart == 1440, seuil == 1440 -> 1440 < 1440 est faux -> pas de penalite.
	assert.False(t, policy.AppliesPenalty(s, now))
}
