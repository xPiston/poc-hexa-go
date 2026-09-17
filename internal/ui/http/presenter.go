package http

import "github.com/xPiston/poc-hexa-go/internal/domain/booking"

// presentBooking et presentResource transforment les entites de domaine en
// representation JSON (equivalent des API Resources Laravel/Symfony). La
// couche de presentation ne fait que LIRE le domaine.

func presentBooking(b *booking.Booking) bookingDTO {
	return bookingDTO{
		ID:          b.ID().String(),
		ResourceID:  b.ResourceID().String(),
		AttendeeID:  b.AttendeeID().String(),
		Status:      string(b.Status()),
		Waitlisted:  b.IsWaitlisted(),
		StartsAt:    b.Slot().Start,
		EndsAt:      b.Slot().End,
		RequestedAt: b.RequestedAt(),
	}
}

func presentBookings(bookings []*booking.Booking) []bookingDTO {
	result := make([]bookingDTO, len(bookings))
	for i, b := range bookings {
		result[i] = presentBooking(b)
	}
	return result
}

func presentResource(r *booking.Resource) resourceDTO {
	return resourceDTO{ID: r.ID().String(), Name: r.Name(), Capacity: r.Capacity()}
}

func presentResources(resources []*booking.Resource) []resourceDTO {
	result := make([]resourceDTO, len(resources))
	for i, r := range resources {
		result[i] = presentResource(r)
	}
	return result
}
