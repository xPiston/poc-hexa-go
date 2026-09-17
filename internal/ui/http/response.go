package http

import (
	"encoding/json"
	"net/http"

	bookingapp "github.com/xPiston/poc-hexa-go/internal/application/booking"
	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// writeError traduit les erreurs METIER en reponses HTTP, en UN SEUL endroit.
// Equivalent Go du DomainExceptionListener/DomainExceptionMapper cote
// Symfony/Quarkus : le type concret de l'erreur pilote le code (409 conflit,
// 422 regle de validite, 404 introuvable).
func writeError(w http.ResponseWriter, err error) {
	switch e := err.(type) {
	case booking.OverlappingBookingError:
		writeJSON(w, http.StatusConflict, errorResponse{Error: "OverlappingBookingError", Message: e.Error()})
	case booking.InvalidBookingTransitionError:
		writeJSON(w, http.StatusConflict, errorResponse{Error: "InvalidBookingTransitionError", Message: e.Error()})
	case booking.CannotCancelBookingError:
		writeJSON(w, http.StatusConflict, errorResponse{Error: "CannotCancelBookingError", Message: e.Error()})
	case booking.NotWaitlistedError:
		writeJSON(w, http.StatusConflict, errorResponse{Error: "NotWaitlistedError", Message: e.Error()})

	case booking.BookingInThePastError:
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "BookingInThePastError", Message: e.Error()})
	case booking.BookingTooFarInAdvanceError:
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "BookingTooFarInAdvanceError", Message: e.Error()})
	case booking.InvalidBookingDurationError:
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "InvalidBookingDurationError", Message: e.Error()})
	case booking.InvalidTimeSlotError:
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "InvalidTimeSlotError", Message: e.Error()})
	case booking.InvalidIdentifierError:
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "InvalidIdentifierError", Message: e.Error()})

	case bookingapp.BookingNotFoundError:
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "BookingNotFoundError", Message: e.Error()})
	case bookingapp.ResourceNotFoundError:
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "ResourceNotFoundError", Message: e.Error()})

	default:
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "InternalError", Message: "une erreur inattendue est survenue"})
	}
}
