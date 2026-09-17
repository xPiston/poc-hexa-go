package config

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/persistence/postgres"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/security"
)

// SeedDemoData insere les donnees de demo (equivalent des fixtures
// Doctrine / DemoDataSeeder Quarkus). Les reservations sont creees VIA LE
// DOMAINE (entites + repository), pas par insertion brute ; ressources et
// utilisateurs, eux, sont des details d'infrastructure inseres directement.
//
// Comptes de demo (mot de passe "password") : alice/bob/carol@booking.test
//
// N'agit que si la table resources est vide, et seulement quand
// BOOKING_BOOTSTRAP_DB=true (desactive sur le conteneur "scheduler" du
// docker-compose, exactement comme BOOTSTRAP_DB=0 cote Symfony).
func (c *Container) SeedDemoData(ctx context.Context) error {
	if !c.bootstrapDB {
		return nil
	}

	resourceRepo := c.resourcePGRepository
	count, err := resourceRepo.Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	everest, err := booking.NewResource(booking.NewResourceID(), "Salle Everest", 1)
	if err != nil {
		return err
	}
	montBlanc, err := booking.NewResource(booking.NewResourceID(), "Salle Mont-Blanc", 1)
	if err != nil {
		return err
	}
	kilimandjaro, err := booking.NewResource(booking.NewResourceID(), "Salle Kilimandjaro", 1)
	if err != nil {
		return err
	}
	coworking, err := booking.NewResource(booking.NewResourceID(), "Espace Coworking (open space)", 4)
	if err != nil {
		return err
	}
	for _, r := range []*booking.Resource{everest, montBlanc, kilimandjaro, coworking} {
		if err := resourceRepo.Insert(ctx, r); err != nil {
			return err
		}
	}

	alice, err := c.createDemoUser(ctx, "Alice Martin", "alice@booking.test")
	if err != nil {
		return err
	}
	bob, err := c.createDemoUser(ctx, "Bob Durand", "bob@booking.test")
	if err != nil {
		return err
	}
	if _, err := c.createDemoUser(ctx, "Carol Nguyen", "carol@booking.test"); err != nil {
		return err
	}

	aliceID, err := booking.ParseAttendeeID(alice)
	if err != nil {
		return err
	}
	bobID, err := booking.ParseAttendeeID(bob)
	if err != nil {
		return err
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	requestedAt := today.AddDate(0, 0, -2)

	for _, offset := range []int{1, 2, 3, 5} {
		day := today.AddDate(0, 0, offset)
		if err := c.confirmedDemoBooking(ctx, everest.ID(), aliceID, atHour(day, 9, 0), atHour(day, 10, 30), requestedAt); err != nil {
			return err
		}
		if err := c.confirmedDemoBooking(ctx, montBlanc.ID(), bobID, atHour(day, 14, 0), atHour(day, 15, 0), requestedAt); err != nil {
			return err
		}
	}

	// Scenario liste d'attente : Everest complet demain 11h-12h (Alice),
	// Bob en attente sur le meme creneau (demande recente pour ne pas expirer).
	tomorrow := today.AddDate(0, 0, 1)
	if err := c.confirmedDemoBooking(ctx, everest.ID(), aliceID, atHour(tomorrow, 11, 0), atHour(tomorrow, 12, 0), requestedAt); err != nil {
		return err
	}
	if err := c.waitlistedDemoBooking(ctx, everest.ID(), bobID, atHour(tomorrow, 11, 0), atHour(tomorrow, 12, 0)); err != nil {
		return err
	}

	return nil
}

func (c *Container) createDemoUser(ctx context.Context, name, email string) (attendeeID string, err error) {
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hachage du mot de passe de demo: %w", err)
	}

	record := postgres.UserRow{
		ID:           security.NewID(),
		AttendeeID:   booking.NewAttendeeID().String(),
		Email:        email,
		Name:         name,
		PasswordHash: string(hash),
	}
	if err := c.Users.Insert(ctx, record); err != nil {
		return "", err
	}
	return record.AttendeeID, nil
}

func (c *Container) confirmedDemoBooking(ctx context.Context, resourceID booking.ResourceID, attendeeID booking.AttendeeID, start, end, requestedAt time.Time) error {
	slot, err := booking.NewTimeSlot(start, end)
	if err != nil {
		return err
	}
	b := booking.RequestBooking(booking.NewBookingID(), resourceID, attendeeID, slot, requestedAt, false)
	if err := b.Confirm(); err != nil {
		return err
	}
	return c.Bookings.Save(ctx, b)
}

func (c *Container) waitlistedDemoBooking(ctx context.Context, resourceID booking.ResourceID, attendeeID booking.AttendeeID, start, end time.Time) error {
	slot, err := booking.NewTimeSlot(start, end)
	if err != nil {
		return err
	}
	b := booking.RequestBooking(booking.NewBookingID(), resourceID, attendeeID, slot, time.Now().UTC(), true)
	return c.Bookings.Save(ctx, b)
}

func atHour(day time.Time, hour, minute int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, time.UTC)
}
