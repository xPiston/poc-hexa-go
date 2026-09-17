package http

import (
	"net/http"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// ResourceHandler est l'adapter entrant HTTP - lecture des ressources et de
// leur planning. Cote LECTURE, on interroge directement les ports de
// repository (CQRS-lite), comme dans les versions Symfony/Quarkus.
type ResourceHandler struct {
	resources booking.ResourceRepository
	bookings  booking.BookingRepository
}

func NewResourceHandler(resources booking.ResourceRepository, bookings booking.BookingRepository) *ResourceHandler {
	return &ResourceHandler{resources: resources, bookings: bookings}
}

func (h *ResourceHandler) Index(w http.ResponseWriter, r *http.Request) {
	resources, err := h.resources.All(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dataEnvelope[[]resourceDTO]{Data: presentResources(resources)})
}

func (h *ResourceHandler) Schedule(w http.ResponseWriter, r *http.Request) {
	resourceID := r.PathValue("resourceID")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	if from == "" || to == "" {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "ValidationError", Message: "Parametres from/to requis."})
		return
	}

	start, err := parseDate(from)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "ValidationError", Message: "Parametre from invalide."})
		return
	}
	end, err := parseDate(to)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "ValidationError", Message: "Parametre to invalide."})
		return
	}

	window, err := booking.NewTimeSlot(start, end)
	if err != nil {
		writeError(w, err)
		return
	}

	id, err := booking.ParseResourceID(resourceID)
	if err != nil {
		writeError(w, err)
		return
	}

	bookings, err := h.bookings.Overlapping(r.Context(), id, window)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dataEnvelope[[]bookingDTO]{Data: presentBookings(bookings)})
}
