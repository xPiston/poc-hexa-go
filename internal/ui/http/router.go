package http

import (
	"net/http"

	"github.com/xPiston/poc-hexa-go/internal/infrastructure/security"
)

// NewRouter assemble les routes de l'API sur un *http.ServeMux (routage par
// pattern, stdlib depuis Go 1.22 : pas besoin d'un routeur tiers pour un POC
// de cette taille). L'authentification (WithUser) s'applique a toutes les
// routes /api ; RequireAuth n'est ajoute qu'aux routes qui l'exigent -
// exactement la separation authentification/autorisation de security.yaml
// cote Symfony (public_access vs ROLE_USER).
func NewRouter(auth security.TokenAuthenticator, authHandler *AuthHandler, bookingHandler *BookingHandler, resourceHandler *ResourceHandler) http.Handler {
	mux := http.NewServeMux()

	// --- Authentification : /api/login est public, /api/me et /api/logout exigent un jeton.
	mux.HandleFunc("POST /api/login", authHandler.Login)
	mux.Handle("GET /api/me", security.RequireAuth(http.HandlerFunc(authHandler.Me)))
	mux.Handle("POST /api/logout", security.RequireAuth(http.HandlerFunc(authHandler.Logout)))

	// --- Ressources : la liste est publique, le planning exige un jeton.
	mux.HandleFunc("GET /api/resources", resourceHandler.Index)
	mux.Handle("GET /api/resources/{resourceID}/schedule", security.RequireAuth(http.HandlerFunc(resourceHandler.Schedule)))

	// --- Reservations : tout exige un jeton.
	mux.Handle("GET /api/bookings", security.RequireAuth(http.HandlerFunc(bookingHandler.Index)))
	mux.Handle("POST /api/bookings", security.RequireAuth(http.HandlerFunc(bookingHandler.Store)))
	mux.Handle("POST /api/bookings/{id}/confirm", security.RequireAuth(http.HandlerFunc(bookingHandler.Confirm)))
	mux.Handle("POST /api/bookings/{id}/cancel", security.RequireAuth(http.HandlerFunc(bookingHandler.Cancel)))

	return withCORS(security.WithUser(auth)(mux))
}

// withCORS est l'equivalent minimal de nelmio/cors-bundle : autorise le
// frontend (autre origine en dev) a appeler l'API.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
