package booking_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func confirmedBooking(t *testing.T, resourceID booking.ResourceID, s booking.TimeSlot) *booking.Booking {
	t.Helper()
	b := booking.RequestBooking(booking.NewBookingID(), resourceID, booking.NewAttendeeID(), s, at("2026-07-01 09:00"), false)
	require.NoError(t, b.Confirm())
	return b
}

func TestSlotAvailabilityChecker_AvailableWhenNoOverlap(t *testing.T) {
	checker := booking.NewSlotAvailabilityChecker()
	resourceID := booking.NewResourceID()
	resource, err := booking.NewResource(resourceID, "Salle", 1)
	require.NoError(t, err)

	existing := []*booking.Booking{confirmedBooking(t, resourceID, slot(t, "2026-07-10 14:00", "2026-07-10 15:00"))}

	assert.True(t, checker.IsAvailable(resource, slot(t, "2026-07-10 10:00", "2026-07-10 11:00"), existing))
}

func TestSlotAvailabilityChecker_UnavailableWhenCapacityOneIsTaken(t *testing.T) {
	checker := booking.NewSlotAvailabilityChecker()
	resourceID := booking.NewResourceID()
	resource, err := booking.NewResource(resourceID, "Salle", 1)
	require.NoError(t, err)

	existing := []*booking.Booking{confirmedBooking(t, resourceID, slot(t, "2026-07-10 10:30", "2026-07-10 11:30"))}

	assert.False(t, checker.IsAvailable(resource, slot(t, "2026-07-10 10:00", "2026-07-10 11:00"), existing))
}

func TestSlotAvailabilityChecker_PendingBookingsDoNotConsumeCapacity(t *testing.T) {
	checker := booking.NewSlotAvailabilityChecker()
	resourceID := booking.NewResourceID()
	resource, err := booking.NewResource(resourceID, "Salle", 1)
	require.NoError(t, err)

	// Reservation qui chevauche mais reste EN_ATTENTE -> ne compte pas.
	pending := booking.RequestBooking(
		booking.NewBookingID(), resourceID, booking.NewAttendeeID(),
		slot(t, "2026-07-10 10:30", "2026-07-10 11:30"), at("2026-07-01 09:00"), false,
	)

	assert.True(t, checker.IsAvailable(resource, slot(t, "2026-07-10 10:00", "2026-07-10 11:00"), []*booking.Booking{pending}))
}

func TestSlotAvailabilityChecker_CapacityGreaterThanOneAllowsConcurrentBookings(t *testing.T) {
	checker := booking.NewSlotAvailabilityChecker()
	resourceID := booking.NewResourceID()
	resource, err := booking.NewResource(resourceID, "Court partage", 2)
	require.NoError(t, err)
	s := slot(t, "2026-07-10 10:00", "2026-07-10 11:00")

	one := []*booking.Booking{confirmedBooking(t, resourceID, slot(t, "2026-07-10 10:00", "2026-07-10 11:00"))}
	assert.True(t, checker.IsAvailable(resource, s, one))

	two := []*booking.Booking{
		confirmedBooking(t, resourceID, slot(t, "2026-07-10 10:00", "2026-07-10 11:00")),
		confirmedBooking(t, resourceID, slot(t, "2026-07-10 10:15", "2026-07-10 10:45")),
	}
	assert.False(t, checker.IsAvailable(resource, s, two))
}
