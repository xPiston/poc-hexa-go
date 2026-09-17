package booking

import (
	"context"
	"time"
)

// ---------------------------------------------------------------------------
// Ports ENTRANTS (driving ports) : un port par use case.
//
// Les adapters primaires (handler HTTP, commande CLI) dependent de CES
// interfaces, jamais des handlers concrets (package application/booking). Le
// branchement interface -> implementation se fait dans la composition root
// (infrastructure/config). On peut donc remplacer l'implementation sans
// toucher aux adapters.
// ---------------------------------------------------------------------------

type CreateBookingUseCase interface {
	Handle(ctx context.Context, cmd CreateBookingCommand) (BookingResult, error)
}

type ConfirmBookingUseCase interface {
	Handle(ctx context.Context, cmd ConfirmBookingCommand) (BookingResult, error)
}

type CancelBookingUseCase interface {
	Handle(ctx context.Context, cmd CancelBookingCommand) (CancellationResult, error)
}

// PromoteFromWaitlistUseCase est declenche par un adapter HTTP ET par
// CancelBookingUseCase (composition de use cases par leurs interfaces,
// exactement comme les adapters).
type PromoteFromWaitlistUseCase interface {
	Handle(ctx context.Context, cmd PromoteFromWaitlistCommand) (PromotionResult, error)
}

// ExpirePendingBookingsUseCase est declenche par un adapter secondaire
// non-HTTP : le scheduler (commande CLI `booking:expire-pending`). Meme use
// case, adapter different : demonstration "un use case, plusieurs adapters
// entrants".
type ExpirePendingBookingsUseCase interface {
	Handle(ctx context.Context) (ExpirationResult, error)
}

// ---------------------------------------------------------------------------
// Ports SORTANTS (driven ports) : le domaine les exprime dans SON vocabulaire
// (Booking, TimeSlot), jamais dans celui d'une techno. Il ignore totalement
// s'il y a derriere PostgreSQL, une map en memoire ou une API distante.
// ---------------------------------------------------------------------------

// BookingRepository persiste les reservations. Deux implementations dans ce
// POC : postgres.BookingRepository (prod / integration) et
// memory.BookingRepository (tests d'application ultra rapides).
type BookingRepository interface {
	Save(ctx context.Context, b *Booking) error
	OfID(ctx context.Context, id BookingID) (*Booking, error) // nil, nil si absent

	// Overlapping retourne les reservations (tous statuts) de la ressource
	// dont le creneau chevauche celui passe en argument. Le use case y
	// applique la regle de capacite.
	Overlapping(ctx context.Context, resourceID ResourceID, slot TimeSlot) ([]*Booking, error)

	// ConfirmedForResource retourne les reservations confirmees restantes sur
	// la ressource, pour recalculer la disponibilite lors d'une promotion de
	// liste d'attente.
	ConfirmedForResource(ctx context.Context, resourceID ResourceID) ([]*Booking, error)

	// WaitlistedForResource retourne les demandes EN_ATTENTE en liste
	// d'attente sur la ressource.
	WaitlistedForResource(ctx context.Context, resourceID ResourceID) ([]*Booking, error)

	// PendingRequestedBefore retourne les reservations EN_ATTENTE demandees
	// avant l'instant donne (candidates a l'expiration par le scheduler).
	PendingRequestedBefore(ctx context.Context, threshold time.Time) ([]*Booking, error)

	// ForAttendee retourne toutes les reservations d'un participant (pour
	// l'espace "mes reservations").
	ForAttendee(ctx context.Context, attendeeID AttendeeID) ([]*Booking, error)
}

// ResourceRepository donne acces aux ressources reservables.
type ResourceRepository interface {
	OfID(ctx context.Context, id ResourceID) (*Resource, error) // nil, nil si absent
	All(ctx context.Context) ([]*Resource, error)
}

// Clock est la source de temps.
//
// On n'appelle JAMAIS time.Now() dans le domaine ou les use cases. Le temps
// est une DEPENDANCE injectee, ce qui rend toute la logique temporelle
// (expiration, penalite d'annulation, passe/futur) 100% deterministe et
// testable via une horloge figee (clock.Fixed).
type Clock interface {
	Now() time.Time
}

// Notifier notifie le participant.
//
// Le domaine exprime QUOI notifier (rappel de creneau, promotion depuis la
// liste d'attente), jamais COMMENT (email, SMS, log...). Le canal reel est un
// detail d'infrastructure.
type Notifier interface {
	RemindUpcoming(ctx context.Context, b *Booking) error
	NotifyWaitlistPromotion(ctx context.Context, b *Booking) error
}
