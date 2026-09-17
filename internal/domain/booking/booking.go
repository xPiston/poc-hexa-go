package booking

import "time"

// Booking est la racine d'agregat du contexte Reservation.
//
// C'est le SEUL type autorise a modifier son propre statut, et il le fait
// exclusivement via transitionTo(), qui consulte la machine a etats
// (BookingStatus). Toute transition illegale echoue par erreur : il est donc
// IMPOSSIBLE de placer une reservation dans un etat incoherent.
//
// Les champs sont NON exportes : l'entite ne peut etre construite que via
// RequestBooking()/ReconstituteBooking(), et lue que via ses methodes. Ca
// garantit qu'aucun code exterieur ne peut court-circuiter les invariants en
// assignant directement un champ.
type Booking struct {
	id          BookingID
	resourceID  ResourceID
	attendeeID  AttendeeID
	slot        TimeSlot
	status      BookingStatus
	waitlisted  bool
	requestedAt time.Time
}

// RequestBooking cree une nouvelle demande de reservation, toujours en EN_ATTENTE.
//
// La validation des contraintes (passe, duree, horizon) et de la
// disponibilite (chevauchement/capacite) est faite AVANT par le use case, car
// elle depend d'informations exterieures a l'agregat (l'horloge et les autres
// reservations de la ressource). L'agregat, lui, garantit ses invariants
// internes et sa machine a etats.
//
// waitlisted = true si la demande entre directement en liste d'attente
// (ressource complete + choix explicite).
func RequestBooking(id BookingID, resourceID ResourceID, attendeeID AttendeeID, slot TimeSlot, requestedAt time.Time, waitlisted bool) *Booking {
	return &Booking{
		id:          id,
		resourceID:  resourceID,
		attendeeID:  attendeeID,
		slot:        slot,
		status:      StatusPending,
		waitlisted:  waitlisted,
		requestedAt: requestedAt,
	}
}

// ReconstituteBooking rehydrate une reservation depuis le stockage. Aucune
// regle n'est rejouee : on reconstruit un etat qui a deja ete valide.
func ReconstituteBooking(id BookingID, resourceID ResourceID, attendeeID AttendeeID, slot TimeSlot, status BookingStatus, waitlisted bool, requestedAt time.Time) *Booking {
	return &Booking{
		id:          id,
		resourceID:  resourceID,
		attendeeID:  attendeeID,
		slot:        slot,
		status:      status,
		waitlisted:  waitlisted,
		requestedAt: requestedAt,
	}
}

func (b *Booking) Confirm() error  { return b.transitionTo(StatusConfirmed) }
func (b *Booking) Expire() error   { return b.transitionTo(StatusExpired) }
func (b *Booking) Complete() error { return b.transitionTo(StatusCompleted) }

// Cancel annule la reservation et applique la penalite selon la politique fournie.
//
// Renvoie CannotCancelBookingError si le creneau est deja passe/termine, ou
// InvalidBookingTransitionError si la reservation n'est pas confirmee.
func (b *Booking) Cancel(policy CancellationPolicy, now time.Time) error {
	if b.slot.HasEndedBy(now) || b.status == StatusCompleted {
		return CannotCancelBookingError{BookingID: b.id}
	}

	target := StatusCancelled
	if policy.AppliesPenalty(b.slot, now) {
		target = StatusCancelledWithPenalty
	}

	return b.transitionTo(target)
}

// PromoteFromWaitlist promeut une reservation depuis la liste d'attente
// (EN_ATTENTE -> CONFIRMEE). Renvoie NotWaitlistedError si la reservation
// n'etait pas en liste d'attente.
func (b *Booking) PromoteFromWaitlist() error {
	if !b.waitlisted {
		return NotWaitlistedError{BookingID: b.id}
	}
	return b.transitionTo(StatusConfirmed)
}

// IsExpirable : une reservation EN_ATTENTE est expirable si elle n'a pas ete
// confirmee dans le delai imparti depuis sa demande.
func (b *Booking) IsExpirable(now time.Time, expirationMinutes int) bool {
	if b.status != StatusPending {
		return false
	}
	deadline := b.requestedAt.Add(time.Duration(expirationMinutes) * time.Minute)
	return !now.Before(deadline)
}

func (b *Booking) transitionTo(target BookingStatus) error {
	if !b.status.CanTransitionTo(target) {
		return InvalidBookingTransitionError{From: b.status, To: target}
	}
	b.status = target
	return nil
}

func (b *Booking) ID() BookingID          { return b.id }
func (b *Booking) ResourceID() ResourceID { return b.resourceID }
func (b *Booking) AttendeeID() AttendeeID { return b.attendeeID }
func (b *Booking) Slot() TimeSlot         { return b.slot }
func (b *Booking) Status() BookingStatus  { return b.status }
func (b *Booking) IsWaitlisted() bool     { return b.waitlisted }
func (b *Booking) IsConfirmed() bool      { return b.status == StatusConfirmed }
func (b *Booking) RequestedAt() time.Time { return b.requestedAt }
