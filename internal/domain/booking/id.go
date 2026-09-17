package booking

import (
	"crypto/rand"
	"fmt"
	"regexp"
	"strings"
)

// Identifiants types du domaine.
//
// POURQUOI un type dedie plutot qu'un simple string ?
//   - Type-safety : une fonction qui attend un BookingID ne peut PAS recevoir
//     un ResourceID par erreur, meme si les deux sont des UUID. Le compilateur
//     attrape la faute avant l'execution.
//   - Validation centralisee : un identifiant invalide ne peut jamais exister
//     en memoire (fail-fast a la construction, voir Parse*).
//
// La generation d'UUID v4 est faite en Go natif (crypto/rand), pour garder le
// domaine litteralement SANS aucune dependance tierce.

var uuidV4Pattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func generateUUIDv4() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		panic(fmt.Sprintf("booking: unable to generate a UUID v4: %v", err))
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40 // version 4
	bytes[8] = (bytes[8] & 0x3f) | 0x80 // variant RFC 4122

	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}

func isValidUUID(value string) bool {
	return value != "" && uuidV4Pattern.MatchString(strings.ToLower(value))
}

// BookingID identifie une reservation.
type BookingID string

// NewBookingID genere un nouvel identifiant.
func NewBookingID() BookingID {
	return BookingID(generateUUIDv4())
}

// ParseBookingID valide une chaine et la transforme en BookingID.
func ParseBookingID(value string) (BookingID, error) {
	value = strings.TrimSpace(value)
	if !isValidUUID(value) {
		return "", InvalidIdentifierError{Type: "BookingID", Value: value}
	}
	return BookingID(value), nil
}

func (id BookingID) String() string { return string(id) }

// ResourceID identifie une ressource reservable.
type ResourceID string

func NewResourceID() ResourceID {
	return ResourceID(generateUUIDv4())
}

func ParseResourceID(value string) (ResourceID, error) {
	value = strings.TrimSpace(value)
	if !isValidUUID(value) {
		return "", InvalidIdentifierError{Type: "ResourceID", Value: value}
	}
	return ResourceID(value), nil
}

func (id ResourceID) String() string { return string(id) }

// AttendeeID identifie la personne qui reserve (participant).
//
// Le domaine ne connait PAS la notion de "compte utilisateur" : il ne
// manipule qu'un identifiant opaque. Le mapping vers un compte applicatif
// est un detail d'infrastructure (voir infrastructure/persistence/postgres).
type AttendeeID string

func NewAttendeeID() AttendeeID {
	return AttendeeID(generateUUIDv4())
}

func ParseAttendeeID(value string) (AttendeeID, error) {
	value = strings.TrimSpace(value)
	if !isValidUUID(value) {
		return "", InvalidIdentifierError{Type: "AttendeeID", Value: value}
	}
	return AttendeeID(value), nil
}

func (id AttendeeID) String() string { return string(id) }
