package booking_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

type waitlistFixture struct {
	service    *booking.WaitlistPromotionService
	resourceID booking.ResourceID
	resource   *booking.Resource
	slot       booking.TimeSlot
}

func newWaitlistFixture(t *testing.T) waitlistFixture {
	t.Helper()
	resourceID := booking.NewResourceID()
	resource, err := booking.NewResource(resourceID, "Salle", 1)
	require.NoError(t, err)

	return waitlistFixture{
		service:    booking.NewWaitlistPromotionService(booking.NewSlotAvailabilityChecker()),
		resourceID: resourceID,
		resource:   resource,
		slot:       slot(t, "2026-07-10 10:00", "2026-07-10 11:00"),
	}
}

func (f waitlistFixture) waitlisted(t *testing.T, requestedAt string, s *booking.TimeSlot) *booking.Booking {
	t.Helper()
	usedSlot := f.slot
	if s != nil {
		usedSlot = *s
	}
	return booking.RequestBooking(booking.NewBookingID(), f.resourceID, booking.NewAttendeeID(), usedSlot, at(requestedAt), true)
}

func TestWaitlistPromotionService_PromotesEarliestCandidate(t *testing.T) {
	f := newWaitlistFixture(t)
	later := f.waitlisted(t, "2026-07-02 09:00", nil)
	earlier := f.waitlisted(t, "2026-07-01 09:00", nil)

	promoted, err := f.service.PromoteNext(f.resource, f.slot, nil, []*booking.Booking{later, earlier})

	require.NoError(t, err)
	assert.Same(t, earlier, promoted)
	assert.Equal(t, booking.StatusConfirmed, earlier.Status())
	assert.Equal(t, booking.StatusPending, later.Status())
}

func TestWaitlistPromotionService_ReturnsNilWhenNoCandidateOverlaps(t *testing.T) {
	f := newWaitlistFixture(t)
	elsewhere := slot(t, "2026-07-10 14:00", "2026-07-10 15:00")
	candidate := f.waitlisted(t, "2026-07-01 09:00", &elsewhere)

	promoted, err := f.service.PromoteNext(f.resource, f.slot, nil, []*booking.Booking{candidate})

	require.NoError(t, err)
	assert.Nil(t, promoted)
	assert.Equal(t, booking.StatusPending, candidate.Status())
}

func TestWaitlistPromotionService_DoesNotPromoteWhenCapacityStillFull(t *testing.T) {
	f := newWaitlistFixture(t)

	// Une reservation confirmee occupe deja la capacite de 1 -> pas de promotion.
	stillConfirmed := booking.RequestBooking(booking.NewBookingID(), f.resourceID, booking.NewAttendeeID(), f.slot, at("2026-07-01 08:00"), false)
	require.NoError(t, stillConfirmed.Confirm())

	candidate := f.waitlisted(t, "2026-07-01 09:00", nil)

	promoted, err := f.service.PromoteNext(f.resource, f.slot, []*booking.Booking{stillConfirmed}, []*booking.Booking{candidate})

	require.NoError(t, err)
	assert.Nil(t, promoted)
	assert.Equal(t, booking.StatusPending, candidate.Status())
}
