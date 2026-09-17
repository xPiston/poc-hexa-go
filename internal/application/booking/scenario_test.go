package bookingapp_test

import (
	"time"

	bookingapp "github.com/xPiston/poc-hexa-go/internal/application/booking"
	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/clock"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/notify"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/persistence/memory"
)

// scenario cable un "hexagone" complet avec des adapters EN MEMOIRE.
//
// C'est exactement ce que fait infrastructure/config.Container en
// production, mais a la main et sans wiring generique : la meme couche
// application fonctionne a l'identique, ce qui demontre son independance
// vis-a-vis de l'infrastructure.
type scenario struct {
	Bookings  *memory.BookingRepository
	Resources *memory.ResourceRepository
	Clock     *clock.Fixed
	Notifier  *notify.Recording

	Create  *bookingapp.CreateBookingHandler
	Confirm *bookingapp.ConfirmBookingHandler
	Cancel  *bookingapp.CancelBookingHandler
	Promote *bookingapp.PromoteFromWaitlistHandler
	Expire  *bookingapp.ExpirePendingBookingsHandler
}

func newScenario(now string) *scenario {
	if now == "" {
		now = "2026-07-03 09:00"
	}

	bookings := memory.NewBookingRepository()
	resources := memory.NewResourceRepository()
	fixedClock := clock.NewFixed(at(now))
	notifier := notify.NewRecording()
	constraints := booking.DefaultBookingConstraints()
	policy := booking.DefaultCancellationPolicy()

	availability := booking.NewSlotAvailabilityChecker()
	promotionService := booking.NewWaitlistPromotionService(availability)

	create := bookingapp.NewCreateBookingHandler(bookings, resources, availability, fixedClock, constraints)
	confirm := bookingapp.NewConfirmBookingHandler(bookings, resources, availability)
	promote := bookingapp.NewPromoteFromWaitlistHandler(bookings, resources, promotionService, notifier)
	cancel := bookingapp.NewCancelBookingHandler(bookings, promote, fixedClock, policy)
	expire := bookingapp.NewExpirePendingBookingsHandler(bookings, fixedClock, constraints)

	return &scenario{
		Bookings: bookings, Resources: resources, Clock: fixedClock, Notifier: notifier,
		Create: create, Confirm: confirm, Cancel: cancel, Promote: promote, Expire: expire,
	}
}

func (s *scenario) withResource(capacity int) booking.ResourceID {
	id := booking.NewResourceID()
	res, err := booking.NewResource(id, "Salle Everest", capacity)
	if err != nil {
		panic(err)
	}
	s.Resources.Add(res)
	return id
}

func at(value string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", value)
	if err != nil {
		panic(err)
	}
	return t.UTC()
}
