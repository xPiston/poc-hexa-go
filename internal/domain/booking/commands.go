package booking

// Les commandes sont les messages d'entree des use cases.
//
// Volontairement en SCALAIRES (string/bool) : c'est un contrat neutre que
// n'importe quel adapter primaire (handler HTTP, commande CLI) peut
// construire sans connaitre les types du domaine. C'est le handler
// applicatif qui traduit ces scalaires en types domaine et fait respecter
// les invariants.

type CreateBookingCommand struct {
	ResourceID         string
	AttendeeID         string
	StartsAt           string
	EndsAt             string
	JoinWaitlistIfFull bool
}

type ConfirmBookingCommand struct {
	BookingID string
}

type CancelBookingCommand struct {
	BookingID string
}

// PromoteFromWaitlistCommand demande la promotion de la liste d'attente sur
// une ressource pour un creneau qui vient de se liberer.
type PromoteFromWaitlistCommand struct {
	ResourceID string
	StartsAt   string
	EndsAt     string
}
