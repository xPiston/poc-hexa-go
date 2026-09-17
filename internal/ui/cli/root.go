// Package cli est le SECOND adapter entrant : la commande CLI (scheduler),
// qui declenche EXACTEMENT les memes ports entrants (interfaces de use case)
// que l'API HTTP. C'est la demonstration "un use case, plusieurs adapters
// entrants" - le meme binaire sert l'API HTTP par defaut, ou execute une
// commande puis quitte si des arguments sont fournis (voir cmd/bookingd).
package cli

import (
	"github.com/spf13/cobra"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// NewRootCommand construit l'arbre de commandes. Sans sous-commande, Run ne
// fait rien : c'est cmd/bookingd qui decide de demarrer le serveur HTTP dans
// ce cas (voir le commentaire du package).
func NewRootCommand(createBooking booking.CreateBookingUseCase, expirePendingBookings booking.ExpirePendingBookingsUseCase) *cobra.Command {
	root := &cobra.Command{
		Use:   "bookingd",
		Short: "API et adapters CLI du POC hexagonal Booking",
	}

	root.AddCommand(newCreateBookingCommand(createBooking))
	root.AddCommand(newExpirePendingBookingsCommand(expirePendingBookings))

	return root
}
