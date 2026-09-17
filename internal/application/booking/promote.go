package bookingapp

import (
	"context"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// PromoteFromWaitlistHandler orchestre le service de domaine
// WaitlistPromotionService (qui, lui, est pur et ne fait aucun effet de bord)
// puis realise les effets de bord techniques : persistance de la reservation
// promue + notification via le port Notifier.
//
// Sert a la fois de use case autonome ET d'etape declenchee par
// CancelBookingHandler.
type PromoteFromWaitlistHandler struct {
	bookings  booking.BookingRepository
	resources booking.ResourceRepository
	promotion *booking.WaitlistPromotionService
	notifier  booking.Notifier
}

func NewPromoteFromWaitlistHandler(bookings booking.BookingRepository, resources booking.ResourceRepository, promotion *booking.WaitlistPromotionService, notifier booking.Notifier) *PromoteFromWaitlistHandler {
	return &PromoteFromWaitlistHandler{bookings: bookings, resources: resources, promotion: promotion, notifier: notifier}
}

func (h *PromoteFromWaitlistHandler) Handle(ctx context.Context, cmd booking.PromoteFromWaitlistCommand) (booking.PromotionResult, error) {
	resourceID, err := booking.ParseResourceID(cmd.ResourceID)
	if err != nil {
		return booking.PromotionResult{}, err
	}

	startsAt, err := parseFlexibleTime(cmd.StartsAt)
	if err != nil {
		return booking.PromotionResult{}, err
	}
	endsAt, err := parseFlexibleTime(cmd.EndsAt)
	if err != nil {
		return booking.PromotionResult{}, err
	}
	freedSlot, err := booking.NewTimeSlot(startsAt, endsAt)
	if err != nil {
		return booking.PromotionResult{}, err
	}

	resource, err := h.resources.OfID(ctx, resourceID)
	if err != nil {
		return booking.PromotionResult{}, err
	}
	if resource == nil {
		return booking.PromotionResult{}, ResourceNotFoundError{ResourceID: resourceID}
	}

	confirmed, err := h.bookings.ConfirmedForResource(ctx, resourceID)
	if err != nil {
		return booking.PromotionResult{}, err
	}
	waitlisted, err := h.bookings.WaitlistedForResource(ctx, resourceID)
	if err != nil {
		return booking.PromotionResult{}, err
	}

	promoted, err := h.promotion.PromoteNext(resource, freedSlot, confirmed, waitlisted)
	if err != nil {
		return booking.PromotionResult{}, err
	}
	if promoted == nil {
		return booking.PromotionResult{}, nil
	}

	if err := h.bookings.Save(ctx, promoted); err != nil {
		return booking.PromotionResult{}, err
	}
	if err := h.notifier.NotifyWaitlistPromotion(ctx, promoted); err != nil {
		return booking.PromotionResult{}, err
	}

	promotedID := promoted.ID().String()
	return booking.PromotionResult{PromotedBookingID: &promotedID}, nil
}
