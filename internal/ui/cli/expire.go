package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

// newExpirePendingBookingsCommand est l'adapter entrant NON-HTTP : la
// CLI/scheduler. Elle declenche EXACTEMENT le meme port entrant
// (ExpirePendingBookingsUseCase) que le reste de l'application.
//
// --every permet de faire tourner ce meme binaire, sans shell ni image de
// base autre que "scratch", comme le conteneur "scheduler" du
// docker-compose : Go n'a pas besoin d'un `while true; do ...; sleep` externe
// pour boucler, un simple time.Ticker suffit.
func newExpirePendingBookingsCommand(useCase booking.ExpirePendingBookingsUseCase) *cobra.Command {
	var every time.Duration

	cmd := &cobra.Command{
		Use:   "booking:expire-pending",
		Short: "Expire les reservations restees EN_ATTENTE au-dela du delai configure",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := runExpirePending(cmd, useCase); err != nil {
				return err
			}
			if every <= 0 {
				return nil
			}

			ticker := time.NewTicker(every)
			defer ticker.Stop()
			for {
				select {
				case <-cmd.Context().Done():
					return nil
				case <-ticker.C:
					if err := runExpirePending(cmd, useCase); err != nil {
						return err
					}
				}
			}
		},
	}

	cmd.Flags().DurationVar(&every, "every", 0, "Repete la commande a cet intervalle (ex: 5m) au lieu de s'executer une seule fois")

	return cmd
}

func runExpirePending(cmd *cobra.Command, useCase booking.ExpirePendingBookingsUseCase) error {
	result, err := useCase.Handle(cmd.Context())
	if err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "%d reservation(s) expiree(s).\n", result.ExpiredCount)
	return nil
}
