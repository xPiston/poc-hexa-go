package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/persistence/postgres"
)

// Tests d'INTEGRATION : ils touchent une vraie base PostgreSQL (Testcontainers).
// Ils prouvent que postgres.BookingRepository respecte le CONTRAT du port,
// exactement comme la version memory et comme les adapters Doctrine/JPA.

func at(value string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", value)
	if err != nil {
		panic(err)
	}
	return t.UTC()
}

func mustSlot(t *testing.T, start, end string) booking.TimeSlot {
	t.Helper()
	s, err := booking.NewTimeSlot(at(start), at(end))
	require.NoError(t, err)
	return s
}

func persistResource(t *testing.T, repo *postgres.ResourceRepository, capacity int) booking.ResourceID {
	t.Helper()
	res, err := booking.NewResource(booking.NewResourceID(), "Salle Everest", capacity)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(context.Background(), res))
	return res.ID()
}

func pendingDBBooking(resourceID booking.ResourceID, slot booking.TimeSlot, requestedAt string, waitlisted bool) *booking.Booking {
	return booking.RequestBooking(booking.NewBookingID(), resourceID, booking.NewAttendeeID(), slot, at(requestedAt), waitlisted)
}

func TestBookingRepository_PersistsAndRehydratesFaithfully(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	resources := postgres.NewResourceRepository(testDB)
	bookings := postgres.NewBookingRepository(testDB)

	resourceID := persistResource(t, resources, 1)
	slot := mustSlot(t, "2026-07-10 10:00", "2026-07-10 11:00")
	b := pendingDBBooking(resourceID, slot, "2026-07-01 09:00", false)

	require.NoError(t, bookings.Save(ctx, b))

	loaded, err := bookings.OfID(ctx, b.ID())
	require.NoError(t, err)
	require.NotNil(t, loaded)
	assert.Equal(t, booking.StatusPending, loaded.Status())
	assert.Equal(t, resourceID, loaded.ResourceID())
	assert.True(t, loaded.Slot().Equal(slot))
}

func TestBookingRepository_ReflectsStateChangeAfterResave(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	resources := postgres.NewResourceRepository(testDB)
	bookings := postgres.NewBookingRepository(testDB)

	resourceID := persistResource(t, resources, 1)
	b := pendingDBBooking(resourceID, mustSlot(t, "2026-07-10 10:00", "2026-07-10 11:00"), "2026-07-01 09:00", false)
	require.NoError(t, bookings.Save(ctx, b))

	require.NoError(t, b.Confirm())
	require.NoError(t, bookings.Save(ctx, b))

	loaded, err := bookings.OfID(ctx, b.ID())
	require.NoError(t, err)
	assert.Equal(t, booking.StatusConfirmed, loaded.Status())
}

func TestBookingRepository_OnlyReturnsOverlappingBookings(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	resources := postgres.NewResourceRepository(testDB)
	bookings := postgres.NewBookingRepository(testDB)

	resourceID := persistResource(t, resources, 1)
	require.NoError(t, bookings.Save(ctx, pendingDBBooking(resourceID, mustSlot(t, "2026-07-10 10:00", "2026-07-10 11:00"), "2026-07-01 09:00", false)))
	require.NoError(t, bookings.Save(ctx, pendingDBBooking(resourceID, mustSlot(t, "2026-07-10 14:00", "2026-07-10 15:00"), "2026-07-01 09:00", false)))

	overlapping, err := bookings.Overlapping(ctx, resourceID, mustSlot(t, "2026-07-10 10:30", "2026-07-10 11:30"))
	require.NoError(t, err)
	assert.Len(t, overlapping, 1)
}

func TestBookingRepository_FiltersConfirmedWaitlistedAndExpirable(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	resources := postgres.NewResourceRepository(testDB)
	bookings := postgres.NewBookingRepository(testDB)

	resourceID := persistResource(t, resources, 1)

	confirmed := pendingDBBooking(resourceID, mustSlot(t, "2026-07-10 10:00", "2026-07-10 11:00"), "2026-07-01 09:00", false)
	require.NoError(t, confirmed.Confirm())
	require.NoError(t, bookings.Save(ctx, confirmed))

	require.NoError(t, bookings.Save(ctx, pendingDBBooking(resourceID, mustSlot(t, "2026-07-10 10:00", "2026-07-10 11:00"), "2026-07-01 09:00", true)))
	require.NoError(t, bookings.Save(ctx, pendingDBBooking(resourceID, mustSlot(t, "2026-07-12 10:00", "2026-07-12 11:00"), "2026-07-01 08:00", false)))

	confirmedList, err := bookings.ConfirmedForResource(ctx, resourceID)
	require.NoError(t, err)
	assert.Len(t, confirmedList, 1)

	waitlisted, err := bookings.WaitlistedForResource(ctx, resourceID)
	require.NoError(t, err)
	assert.Len(t, waitlisted, 1)

	pending, err := bookings.PendingRequestedBefore(ctx, at("2026-07-01 09:00"))
	require.NoError(t, err)
	assert.Len(t, pending, 1)
}
