package notify

import (
	"context"
	"fmt"
	"net/smtp"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// SMTP est un Notifier qui envoie un email via SMTP (visible dans Mailpit en
// dev/docker-compose). Le domaine ne transporte qu'un AttendeeID (opaque) :
// on derive une adresse de demonstration. Dans un vrai systeme, un port
// ContactResolver resoudrait l'email a partir de l'AttendeeID.
type SMTP struct {
	addr string // host:port, sans authentification (Mailpit)
	from string
}

func NewSMTP(addr, from string) *SMTP {
	return &SMTP{addr: addr, from: from}
}

func (n *SMTP) RemindUpcoming(_ context.Context, b *booking.Booking) error {
	return n.send(
		b,
		"Rappel : votre creneau approche",
		fmt.Sprintf("Votre reservation %s debute le %s.", b.ID(), b.Slot().Start.Format("02/01/2006 15:04")),
	)
}

func (n *SMTP) NotifyWaitlistPromotion(_ context.Context, b *booking.Booking) error {
	return n.send(
		b,
		"Bonne nouvelle : vous etes confirme",
		fmt.Sprintf(
			"Une place s'est liberee : votre reservation %s (creneau du %s) est confirmee.",
			b.ID(), b.Slot().Start.Format("02/01/2006 15:04"),
		),
	)
}

func (n *SMTP) send(b *booking.Booking, subject, body string) error {
	to := fmt.Sprintf("%s@booking.test", b.AttendeeID())
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s\r\n", n.from, to, subject, body)

	return smtp.SendMail(n.addr, nil, n.from, []string{to}, []byte(msg))
}
