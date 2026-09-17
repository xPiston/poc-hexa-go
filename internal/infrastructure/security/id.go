package security

import (
	"crypto/rand"
	"fmt"
)

// NewID genere un UUID v4 pour les identifiants d'infrastructure (compte
// utilisateur...) qui n'ont pas de sens dans le domaine metier (le domaine,
// lui, ne connait que AttendeeID). Duplique volontairement la generation
// d'UUID du domaine plutot que d'en dependre : ce sont deux concepts
// distincts qui ne doivent pas partager de code par coincidence.
func NewID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		panic(fmt.Sprintf("security: unable to generate a UUID v4: %v", err))
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}
