// Package memory fournit des implementations en memoire des ports de
// persistance. Aucune dependance externe -> utilisables dans les tests
// d'application "ultra rapides" et comme preuve d'interchangeabilite face aux
// adapters postgres (meme interface, techno radicalement differente).
package memory

import (
	"context"
	"sync"
	"time"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

type BookingRepository struct {
	mu       sync.RWMutex
	bookings map[booking.BookingID]*booking.Booking
}

func NewBookingRepository() *BookingRepository {
	return &BookingRepository{bookings: make(map[booking.BookingID]*booking.Booking)}
}

func (r *BookingRepository) Save(_ context.Context, b *booking.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bookings[b.ID()] = b
	return nil
}

func (r *BookingRepository) OfID(_ context.Context, id booking.BookingID) (*booking.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.bookings[id], nil
}

func (r *BookingRepository) Overlapping(_ context.Context, resourceID booking.ResourceID, slot booking.TimeSlot) ([]*booking.Booking, error) {
	return r.filter(func(b *booking.Booking) bool {
		return b.ResourceID() == resourceID && b.Slot().Overlaps(slot)
	}), nil
}

func (r *BookingRepository) ConfirmedForResource(_ context.Context, resourceID booking.ResourceID) ([]*booking.Booking, error) {
	return r.filter(func(b *booking.Booking) bool {
		return b.ResourceID() == resourceID && b.Status() == booking.StatusConfirmed
	}), nil
}

func (r *BookingRepository) WaitlistedForResource(_ context.Context, resourceID booking.ResourceID) ([]*booking.Booking, error) {
	return r.filter(func(b *booking.Booking) bool {
		return b.ResourceID() == resourceID && b.IsWaitlisted() && b.Status() == booking.StatusPending
	}), nil
}

func (r *BookingRepository) PendingRequestedBefore(_ context.Context, threshold time.Time) ([]*booking.Booking, error) {
	return r.filter(func(b *booking.Booking) bool {
		return b.Status() == booking.StatusPending && b.RequestedAt().Before(threshold)
	}), nil
}

func (r *BookingRepository) ForAttendee(_ context.Context, attendeeID booking.AttendeeID) ([]*booking.Booking, error) {
	return r.filter(func(b *booking.Booking) bool {
		return b.AttendeeID() == attendeeID
	}), nil
}

func (r *BookingRepository) filter(predicate func(*booking.Booking) bool) []*booking.Booking {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*booking.Booking, 0)
	for _, b := range r.bookings {
		if predicate(b) {
			result = append(result, b)
		}
	}
	return result
}
