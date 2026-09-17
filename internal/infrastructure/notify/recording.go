package notify

import (
	"context"
	"sync"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// Recording est un Notifier qui ENREGISTRE les notifications au lieu de les
// envoyer. Sert de "fake" pour les tests d'application (on affirme que la
// bonne notification a ete emise).
type Recording struct {
	mu         sync.Mutex
	reminders  []string
	promotions []string
}

func NewRecording() *Recording {
	return &Recording{}
}

func (n *Recording) RemindUpcoming(_ context.Context, b *booking.Booking) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.reminders = append(n.reminders, b.ID().String())
	return nil
}

func (n *Recording) NotifyWaitlistPromotion(_ context.Context, b *booking.Booking) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.promotions = append(n.promotions, b.ID().String())
	return nil
}

func (n *Recording) Reminders() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.reminders...)
}

func (n *Recording) Promotions() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.promotions...)
}
