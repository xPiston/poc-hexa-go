package http

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/xPiston/poc-hexa-go/internal/infrastructure/persistence/postgres"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/security"
)

// AuthHandler est l'adapter entrant d'AUTHENTIFICATION (jetons Bearer). Hors
// coeur metier : le domaine ne connait que des AttendeeID opaques.
type AuthHandler struct {
	users *postgres.Users
}

func NewAuthHandler(users *postgres.Users) *AuthHandler {
	return &AuthHandler{users: users}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	user, err := h.users.ByEmail(r.Context(), req.Email)
	if err != nil {
		writeError(w, err)
		return
	}
	if user == nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Error: "InvalidCredentials", Message: "Identifiants invalides."})
		return
	}

	token, err := generateToken()
	if err != nil {
		writeError(w, err)
		return
	}
	if err := h.users.CreateToken(r.Context(), token, user.ID); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, loginResponse{
		Token: token,
		User:  userDTO{ID: user.ID, Name: user.Name, Email: user.Email, AttendeeID: user.AttendeeID},
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, _ := security.UserFromContext(r.Context())
	writeJSON(w, http.StatusOK, struct {
		User userDTO `json:"user"`
	}{User: userDTO{ID: user.ID, Name: user.Name, Email: user.Email, AttendeeID: user.AttendeeID}})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		if err := h.users.DeleteToken(r.Context(), token); err != nil {
			writeError(w, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func generateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
