package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// BookingRepository est l'implementation PostgreSQL du port
// booking.BookingRepository. Le domaine ignore totalement qu'il y a du SQL
// derriere : c'est le mapping row <-> Booking, fait ici, qui joue le role
// d'anti-corruption entre le stockage et l'agregat de domaine.
type BookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Save(ctx context.Context, b *booking.Booking) error {
	const query = `
		insert into bookings (id, resource_id, attendee_id, starts_at, ends_at, status, waitlisted, requested_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8)
		on conflict (id) do update set
			resource_id = excluded.resource_id,
			attendee_id = excluded.attendee_id,
			starts_at = excluded.starts_at,
			ends_at = excluded.ends_at,
			status = excluded.status,
			waitlisted = excluded.waitlisted,
			requested_at = excluded.requested_at
	`
	_, err := r.db.ExecContext(ctx, query,
		b.ID().String(), b.ResourceID().String(), b.AttendeeID().String(),
		b.Slot().Start, b.Slot().End, string(b.Status()), b.IsWaitlisted(), b.RequestedAt(),
	)
	if err != nil {
		return fmt.Errorf("postgres: enregistrement de la reservation %s: %w", b.ID(), err)
	}
	return nil
}

func (r *BookingRepository) OfID(ctx context.Context, id booking.BookingID) (*booking.Booking, error) {
	const query = `
		select id, resource_id, attendee_id, starts_at, ends_at, status, waitlisted, requested_at
		from bookings where id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id.String())
	b, err := scanBooking(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return b, err
}

func (r *BookingRepository) Overlapping(ctx context.Context, resourceID booking.ResourceID, slot booking.TimeSlot) ([]*booking.Booking, error) {
	// Chevauchement demi-ouvert : starts_at < slot.End ET ends_at > slot.Start.
	const query = `
		select id, resource_id, attendee_id, starts_at, ends_at, status, waitlisted, requested_at
		from bookings where resource_id = $1 and starts_at < $2 and ends_at > $3
	`
	return r.queryBookings(ctx, query, resourceID.String(), slot.End, slot.Start)
}

func (r *BookingRepository) ConfirmedForResource(ctx context.Context, resourceID booking.ResourceID) ([]*booking.Booking, error) {
	const query = `
		select id, resource_id, attendee_id, starts_at, ends_at, status, waitlisted, requested_at
		from bookings where resource_id = $1 and status = $2
	`
	return r.queryBookings(ctx, query, resourceID.String(), string(booking.StatusConfirmed))
}

func (r *BookingRepository) WaitlistedForResource(ctx context.Context, resourceID booking.ResourceID) ([]*booking.Booking, error) {
	const query = `
		select id, resource_id, attendee_id, starts_at, ends_at, status, waitlisted, requested_at
		from bookings where resource_id = $1 and waitlisted = true and status = $2
		order by requested_at asc
	`
	return r.queryBookings(ctx, query, resourceID.String(), string(booking.StatusPending))
}

func (r *BookingRepository) PendingRequestedBefore(ctx context.Context, threshold time.Time) ([]*booking.Booking, error) {
	const query = `
		select id, resource_id, attendee_id, starts_at, ends_at, status, waitlisted, requested_at
		from bookings where status = $1 and requested_at < $2
	`
	return r.queryBookings(ctx, query, string(booking.StatusPending), threshold)
}

func (r *BookingRepository) ForAttendee(ctx context.Context, attendeeID booking.AttendeeID) ([]*booking.Booking, error) {
	const query = `
		select id, resource_id, attendee_id, starts_at, ends_at, status, waitlisted, requested_at
		from bookings where attendee_id = $1
		order by starts_at asc
	`
	return r.queryBookings(ctx, query, attendeeID.String())
}

func (r *BookingRepository) queryBookings(ctx context.Context, query string, args ...any) ([]*booking.Booking, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres: requete reservations: %w", err)
	}
	defer rows.Close()

	result := make([]*booking.Booking, 0)
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanBooking(row rowScanner) (*booking.Booking, error) {
	var (
		id, resourceID, attendeeID, status string
		startsAt, endsAt, requestedAt      time.Time
		waitlisted                         bool
	)

	if err := row.Scan(&id, &resourceID, &attendeeID, &startsAt, &endsAt, &status, &waitlisted, &requestedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("postgres: lecture d'une reservation: %w", err)
	}

	bookingID, err := booking.ParseBookingID(id)
	if err != nil {
		return nil, err
	}
	parsedResourceID, err := booking.ParseResourceID(resourceID)
	if err != nil {
		return nil, err
	}
	attendeeIDValue, err := booking.ParseAttendeeID(attendeeID)
	if err != nil {
		return nil, err
	}
	slot, err := booking.NewTimeSlot(startsAt, endsAt)
	if err != nil {
		return nil, err
	}

	return booking.ReconstituteBooking(
		bookingID, parsedResourceID, attendeeIDValue,
		slot, booking.BookingStatus(status), waitlisted, requestedAt,
	), nil
}
