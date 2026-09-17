package security

import (
	"context"
	"net/http"
	"strings"
)

// TokenAuthenticator traduit un jeton Bearer en identite. Renvoie
// (nil, nil) si le jeton est absent/inconnu (pas une erreur technique, juste
// "non authentifie") : c'est au middleware de decider si la route l'exige.
type TokenAuthenticator interface {
	Authenticate(ctx context.Context, token string) (*AuthenticatedUser, error)
}

type contextKey struct{}

var userContextKey = contextKey{}

// WithUser essaie de resoudre l'utilisateur a partir de l'en-tete
// "Authorization: Bearer <token>" et le place dans le contexte de requete si
// trouve. Ne bloque JAMAIS la requete : c'est RequireAuth qui applique la
// contrainte, exactement comme security.yaml separe l'authentification
// (access_token) du controle d'acces (access_control) cote Symfony.
func WithUser(auth TokenAuthenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if token, ok := strings.CutPrefix(header, "Bearer "); ok {
				if user, err := auth.Authenticate(r.Context(), token); err == nil && user != nil {
					r = r.WithContext(context.WithValue(r.Context(), userContextKey, user))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAuth renvoie 401 si aucun utilisateur authentifie n'est present
// dans le contexte (donc aucun jeton Bearer valide n'a ete fourni).
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserFromContext(r.Context()); !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// UserFromContext lit l'utilisateur authentifie place par WithUser.
func UserFromContext(ctx context.Context) (*AuthenticatedUser, bool) {
	user, ok := ctx.Value(userContextKey).(*AuthenticatedUser)
	return user, ok
}
