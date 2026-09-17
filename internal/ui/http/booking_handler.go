package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/security"
)

var uuidV4Pattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

var errInvalidDate = errors.New("invalid date")

// BookingHandler est l'adapter entrant HTTP du contexte Reservation.
//
// ECRITURES via les PORTS ENTRANTS (interfaces de use case) ; LECTURES via le
// port BookingRepository (CQRS-lite). Le meme use case CreateBooking est
// aussi expose en CLI (voir ui/cli) : un coeur, plusieurs adapters entrants.
type BookingHandler struct {
	create   booking.CreateBookingUseCase
	confirm  booking.ConfirmBookingUseCase
	cancel   booking.CancelBookingUseCase
	bookings booking.BookingRepository
}

func NewBookingHandler(create booking.CreateBookingUseCase, confirm booking.ConfirmBookingUseCase, cancel booking.CancelBookingUseCase, bookings booking.BookingRepository) *BookingHandler {
	return &BookingHandler{create: create, confirm: confirm, cancel: cancel, bookings: bookings}
}

func (h *BookingHandler) Index(w http.ResponseWriter, r *http.Request) {
	user, _ := security.UserFromContext(r.Context())
	attendeeID, err := booking.ParseAttendeeID(user.AttendeeID)
	if err != nil {
		writeError(w, err)
		return
	}

	bookings, err := h.bookings.ForAttendee(r.Context(), attendeeID)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dataEnvelope[[]bookingDTO]{Data: presentBookings(bookings)})
}

func (h *BookingHandler) Store(w http.ResponseWriter, r *http.Request) {
	user, _ := security.UserFromContext(r.Context())

	var req createBookingRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	if violations := validateCreateBooking(req); len(violations) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "ValidationError", Message: "Les donnees envoyees sont invalides.", Violations: violations})
		return
	}

	result, err := h.create.Handle(r.Context(), booking.CreateBookingCommand{
		ResourceID:         req.ResourceID,
		AttendeeID:         user.AttendeeID,
		StartsAt:           req.StartsAt,
		EndsAt:             req.EndsAt,
		JoinWaitlistIfFull: req.JoinWaitlist,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	h.respondWithBooking(w, r, result.BookingID, http.StatusCreated)
}

func (h *BookingHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	result, err := h.confirm.Handle(r.Context(), booking.ConfirmBookingCommand{BookingID: id})
	if err != nil {
		writeError(w, err)
		return
	}

	h.respondWithBooking(w, r, result.BookingID, http.StatusOK)
}

func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	result, err := h.cancel.Handle(r.Context(), booking.CancelBookingCommand{BookingID: id})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, cancellationResultDTO{
		ID:                result.BookingID,
		Status:            result.Status,
		PenaltyApplied:    result.PenaltyApplied,
		PromotedBookingID: result.PromotedBookingID,
	})
}

func (h *BookingHandler) respondWithBooking(w http.ResponseWriter, r *http.Request, bookingID string, status int) {
	id, err := booking.ParseBookingID(bookingID)
	if err != nil {
		writeError(w, err)
		return
	}
	b, err := h.bookings.OfID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, status, dataEnvelope[bookingDTO]{Data: presentBooking(b)})
}

// validateCreateBooking effectue une validation TECHNIQUE uniquement
// (presence, format, coherence). Les regles METIER (passe, duree,
// disponibilite) restent dans le domaine.
func validateCreateBooking(req createBookingRequest) map[string]string {
	violations := make(map[string]string)

	if !uuidV4Pattern.MatchString(req.ResourceID) {
		violations["resource_id"] = "UUID de ressource requis."
	}

	start, startErr := parseDate(req.StartsAt)
	end, endErr := parseDate(req.EndsAt)
	if startErr != nil {
		violations["starts_at"] = "Date de debut invalide."
	}
	if endErr != nil {
		violations["ends_at"] = "Date de fin invalide."
	}
	if startErr == nil && endErr == nil && !end.After(start) {
		violations["ends_at"] = "La fin doit etre posterieure au debut."
	}

	return violations
}

func parseDate(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, errInvalidDate
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errInvalidDate
}
