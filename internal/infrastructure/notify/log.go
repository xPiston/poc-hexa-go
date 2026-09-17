// Package notify fournit les adapters sortants du port booking.Notifier.
package notify

import (
	"context"
	"log/slog"
	"time"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// Log est un Notifier qui ECRIT DANS LES LOGS.
//
// "Fake" ideal pour la demo/dev : on visualise les notifications dans les
// logs sans configurer de vrai canal. Selectionne via la variable
// d'environnement BOOKING_NOTIFIER=log.
type Log struct {
	logger *slog.Logger
}

func NewLog(logger *slog.Logger) *Log {
	return &Log{logger: logger}
}

func (n *Log) RemindUpcoming(_ context.Context, b *booking.Booking) error {
	n.logger.Info("[Booking] Rappel de creneau a venir", n.attrs(b)...)
	return nil
}

func (n *Log) NotifyWaitlistPromotion(_ context.Context, b *booking.Booking) error {
	n.logger.Info("[Booking] Promotion depuis la liste d'attente", n.attrs(b)...)
	return nil
}

func (n *Log) attrs(b *booking.Booking) []any {
	return []any{
		"booking_id", b.ID().String(),
		"attendee_id", b.AttendeeID().String(),
		"resource_id", b.ResourceID().String(),
		"starts_at", b.Slot().Start.Format(time.RFC3339),
	}
}
