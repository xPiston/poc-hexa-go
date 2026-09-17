// Package security fournit l'authentification par jeton Bearer (concern
// SECURITE, couche infrastructure). Le domaine ne connait qu'un AttendeeID
// opaque, jamais ces types.
package security

// AuthenticatedUser est l'identite portee dans le contexte de requete une
// fois le jeton Bearer valide.
type AuthenticatedUser struct {
	ID         string
	AttendeeID string
	Email      string
	Name       string
}
