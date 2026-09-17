// Package http est l'adapter entrant HTTP (JAX-RS/Symfony controllers cote
// PHP/Java, ici de simples handlers net/http). ECRITURES via les PORTS
// ENTRANTS (interfaces de use case) ; LECTURES via les ports repository
// (CQRS-lite). Les erreurs metier remontent et sont traduites en HTTP par
// mapDomainError (voir errors.go), en un seul endroit.
package http

import "time"

// dataEnvelope enveloppe { "data": ... }, comme les API Resources cote
// Symfony/Laravel.
type dataEnvelope[T any] struct {
	Data T `json:"data"`
}

type errorResponse struct {
	Error      string            `json:"error"`
	Message    string            `json:"message"`
	Violations map[string]string `json:"violations,omitempty"`
}

type bookingDTO struct {
	ID          string    `json:"id"`
	ResourceID  string    `json:"resource_id"`
	AttendeeID  string    `json:"attendee_id"`
	Status      string    `json:"status"`
	Waitlisted  bool      `json:"waitlisted"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	RequestedAt time.Time `json:"requested_at"`
}

type resourceDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
}

type userDTO struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	AttendeeID string `json:"attendee_id"`
}

type cancellationResultDTO struct {
	ID                string  `json:"id"`
	Status            string  `json:"status"`
	PenaltyApplied    bool    `json:"penalty_applied"`
	PromotedBookingID *string `json:"promoted_booking_id"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string  `json:"token"`
	User  userDTO `json:"user"`
}

type createBookingRequest struct {
	ResourceID   string `json:"resource_id"`
	StartsAt     string `json:"starts_at"`
	EndsAt       string `json:"ends_at"`
	JoinWaitlist bool   `json:"join_waitlist"`
}
