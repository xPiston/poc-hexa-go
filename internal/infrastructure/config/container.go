// Package config est la COMPOSITION ROOT : elle relie chaque PORT (interface
// du domaine) a son ADAPTER. C'est le seul endroit qui connait les deux
// cotes. Changer d'implementation se fait ici, sans toucher au domaine ni aux
// use cases. Equivalent Go de config/services.yaml (Symfony) /
// CompositionRoot.java (Quarkus) : le domaine, les use cases et les services
// de domaine restent de simples types Go sans la moindre dependance
// framework, uniquement assembles ici par de simples appels de constructeur -
// Go n'a pas besoin d'un conteneur DI pour ca.
package config

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	stdhttp "net/http"

	bookingapp "github.com/xPiston/poc-hexa-go/internal/application/booking"
	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/clock"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/notify"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/persistence/postgres"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/security"
	uihttp "github.com/xPiston/poc-hexa-go/internal/ui/http"
)

type Container struct {
	DB *sql.DB

	Bookings  booking.BookingRepository
	Resources booking.ResourceRepository
	Clock     booking.Clock
	Notifier  booking.Notifier

	CreateBooking  booking.CreateBookingUseCase
	ConfirmBooking booking.ConfirmBookingUseCase
	CancelBooking  booking.CancelBookingUseCase
	Promote        booking.PromoteFromWaitlistUseCase
	Expire         booking.ExpirePendingBookingsUseCase

	Users *postgres.Users
	Auth  security.TokenAuthenticator

	HTTPHandler stdhttp.Handler

	resourcePGRepository *postgres.ResourceRepository
	bootstrapDB          bool
}

// Load lit la configuration depuis l'environnement, ouvre la connexion
// PostgreSQL, applique les migrations et cable l'integralite de l'hexagone.
func Load() (*Container, error) {
	dsn := getEnv("DB_URL", "postgres://app:secret@localhost:5432/app?sslmode=disable")
	db, err := postgres.Open(dsn)
	if err != nil {
		return nil, err
	}

	if err := postgres.Migrate(context.Background(), db); err != nil {
		db.Close()
		return nil, fmt.Errorf("config: migration: %w", err)
	}

	// --- Value objects de configuration (equivalent des parametres booking.* de services.yaml) ---
	constraints := booking.BookingConstraints{
		MinDurationMinutes:       getEnvInt("BOOKING_MIN_DURATION_MINUTES", 15),
		MaxDurationMinutes:       getEnvInt("BOOKING_MAX_DURATION_MINUTES", 8*60),
		MaxDaysAhead:             getEnvInt("BOOKING_MAX_DAYS_AHEAD", 30),
		PendingExpirationMinutes: getEnvInt("BOOKING_PENDING_EXPIRATION_MINUTES", 15),
	}
	policy := booking.NewCancellationPolicy(getEnvInt("BOOKING_PENALTY_THRESHOLD_HOURS", 24))

	// --- Ports SORTANTS -> adapters d'infrastructure ---
	bookingRepo := postgres.NewBookingRepository(db)
	resourceRepo := postgres.NewResourceRepository(db)
	systemClock := clock.NewSystem()
	users := postgres.NewUsers(db)
	auth := postgres.NewTokenAuthenticator(db)

	var notifier booking.Notifier
	if getEnv("BOOKING_NOTIFIER", "smtp") == "log" {
		notifier = notify.NewLog(slog.Default())
	} else {
		notifier = notify.NewSMTP(getEnv("MAILER_ADDR", "localhost:1025"), getEnv("BOOKING_MAIL_FROM", "no-reply@booking.test"))
	}

	// --- Services de domaine ---
	availability := booking.NewSlotAvailabilityChecker()
	promotionService := booking.NewWaitlistPromotionService(availability)

	// --- Ports ENTRANTS -> handlers applicatifs ---
	createBooking := bookingapp.NewCreateBookingHandler(bookingRepo, resourceRepo, availability, systemClock, constraints)
	confirmBooking := bookingapp.NewConfirmBookingHandler(bookingRepo, resourceRepo, availability)
	promote := bookingapp.NewPromoteFromWaitlistHandler(bookingRepo, resourceRepo, promotionService, notifier)
	cancelBooking := bookingapp.NewCancelBookingHandler(bookingRepo, promote, systemClock, policy)
	expire := bookingapp.NewExpirePendingBookingsHandler(bookingRepo, systemClock, constraints)

	// --- Adapter entrant HTTP ---
	authHandler := uihttp.NewAuthHandler(users)
	bookingHandler := uihttp.NewBookingHandler(createBooking, confirmBooking, cancelBooking, bookingRepo)
	resourceHandler := uihttp.NewResourceHandler(resourceRepo, bookingRepo)
	httpHandler := uihttp.NewRouter(auth, authHandler, bookingHandler, resourceHandler)

	container := &Container{
		DB:        db,
		Bookings:  bookingRepo,
		Resources: resourceRepo,
		Clock:     systemClock,
		Notifier:  notifier,

		CreateBooking:  createBooking,
		ConfirmBooking: confirmBooking,
		CancelBooking:  cancelBooking,
		Promote:        promote,
		Expire:         expire,

		Users: users,
		Auth:  auth,

		HTTPHandler: httpHandler,

		resourcePGRepository: resourceRepo,
		bootstrapDB:          getEnvBool("BOOKING_BOOTSTRAP_DB", true),
	}

	// Comme le StartupEvent de DemoDataSeeder cote Quarkus : s'execute a
	// chaque demarrage du binaire (serveur ou CLI), idempotent par construction.
	if err := container.SeedDemoData(context.Background()); err != nil {
		db.Close()
		return nil, fmt.Errorf("config: seed de demo: %w", err)
	}

	return container, nil
}

func (c *Container) Close() error {
	return c.DB.Close()
}
