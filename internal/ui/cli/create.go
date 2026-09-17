package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// newCreateBookingCommand est le SECOND adapter entrant pour le MEME use
// case que POST /api/bookings. Preuve directe : "un use case, deux adapters
// entrants" (HTTP + CLI).
func newCreateBookingCommand(useCase booking.CreateBookingUseCase) *cobra.Command {
	var waitlist bool

	cmd := &cobra.Command{
		Use:   "booking:create <resource-id> <attendee-id> <starts-at> <ends-at>",
		Short: "Cree une reservation via le use case CreateBooking (adapter CLI)",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := useCase.Handle(cmd.Context(), booking.CreateBookingCommand{
				ResourceID:         args[0],
				AttendeeID:         args[1],
				StartsAt:           args[2],
				EndsAt:             args[3],
				JoinWaitlistIfFull: waitlist,
			})
			if err != nil {
				return err
			}

			suffix := ""
			if result.Waitlisted {
				suffix = ", liste d'attente"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Reservation %s creee (statut %s%s).\n", result.BookingID, result.Status, suffix)
			return nil
		},
	}

	cmd.Flags().BoolVar(&waitlist, "waitlist", false, "S'inscrire en liste d'attente si complet")

	return cmd
}
