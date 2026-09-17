package http_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/xPiston/poc-hexa-go/internal/infrastructure/config"
	"github.com/xPiston/poc-hexa-go/internal/infrastructure/persistence/postgres"
	"github.com/xPiston/poc-hexa-go/internal/testsupport"
)

// Tests de CONTRAT de l'API REST (adapter entrant HTTP), version Go.
// Memes comportements que les versions Symfony/Quarkus : auth par jeton,
// validation, traduction des erreurs metier en codes HTTP, format de sortie.

func newTestServer(t *testing.T) (*httptest.Server, *sql.DB) {
	t.Helper()

	dsn, terminate, err := testsupport.StartPostgres(context.Background())
	require.NoError(t, err)
	t.Cleanup(func() { terminate(context.Background()) })

	t.Setenv("DB_URL", dsn)
	t.Setenv("BOOKING_BOOTSTRAP_DB", "false")
	t.Setenv("BOOKING_NOTIFIER", "log")

	container, err := config.Load()
	require.NoError(t, err)
	t.Cleanup(func() { container.Close() })

	server := httptest.NewServer(container.HTTPHandler)
	t.Cleanup(server.Close)

	return server, container.DB
}

type testUser struct {
	Email string
	Token string
}

func makeUser(t *testing.T, db *sql.DB) testUser {
	t.Helper()
	users := postgres.NewUsers(db)

	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	require.NoError(t, err)

	email := fmt.Sprintf("%d@booking.test", time.Now().UnixNano())
	record := postgres.UserRow{ID: newUUID(), AttendeeID: newUUID(), Email: email, Name: "Test User", PasswordHash: string(hash)}
	require.NoError(t, users.Insert(context.Background(), record))

	token := newToken()
	require.NoError(t, users.CreateToken(context.Background(), token, record.ID))

	return testUser{Email: email, Token: token}
}

func seedResource(t *testing.T, db *sql.DB, capacity int) string {
	t.Helper()
	id := newUUID()
	_, err := db.Exec(`insert into resources (id, name, capacity) values ($1, $2, $3)`, id, "Salle Test", capacity)
	require.NoError(t, err)
	return id
}

func futureSlot() map[string]any {
	start := time.Now().UTC().AddDate(0, 0, 2).Truncate(time.Hour)
	return map[string]any{
		"starts_at": start.Format(time.RFC3339),
		"ends_at":   start.Add(time.Hour).Format(time.RFC3339),
	}
}

func doJSON(t *testing.T, server *httptest.Server, method, path, token string, body map[string]any) (int, map[string]any) {
	t.Helper()

	var reader *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}

	req, err := http.NewRequest(method, server.URL+path, reader)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := server.Client().Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var parsed map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&parsed)

	return resp.StatusCode, parsed
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// newToken produit un jeton de la meme forme que celui genere par
// AuthHandler.Login (32 octets en hexadecimal, soit 64 caracteres : la
// colonne token est un varchar(64)).
func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func TestAPI_RefusesCreationWithoutAuthentication(t *testing.T) {
	server, _ := newTestServer(t)
	status, _ := doJSON(t, server, http.MethodPost, "/api/bookings", "", map[string]any{})
	require.Equal(t, http.StatusUnauthorized, status)
}

func TestAPI_ExposesPublicResourceList(t *testing.T) {
	server, db := newTestServer(t)
	seedResource(t, db, 1)

	status, body := doJSON(t, server, http.MethodGet, "/api/resources", "", nil)
	require.Equal(t, http.StatusOK, status)
	data, ok := body["data"].([]any)
	require.True(t, ok)
	require.Len(t, data, 1)
}

func TestAPI_IssuesTokenViaLogin(t *testing.T) {
	server, db := newTestServer(t)
	user := makeUser(t, db)

	status, body := doJSON(t, server, http.MethodPost, "/api/login", "", map[string]any{"email": user.Email, "password": "password"})
	require.Equal(t, http.StatusOK, status)
	require.NotEmpty(t, body["token"])
}

func TestAPI_CreatesPendingBooking(t *testing.T) {
	server, db := newTestServer(t)
	user := makeUser(t, db)
	resourceID := seedResource(t, db, 1)

	body := futureSlot()
	body["resource_id"] = resourceID

	status, resp := doJSON(t, server, http.MethodPost, "/api/bookings", user.Token, body)
	require.Equal(t, http.StatusCreated, status)
	data := resp["data"].(map[string]any)
	require.Equal(t, "EN_ATTENTE", data["status"])
	require.Equal(t, false, data["waitlisted"])
}

func TestAPI_ConfirmsExistingBooking(t *testing.T) {
	server, db := newTestServer(t)
	user := makeUser(t, db)
	resourceID := seedResource(t, db, 1)

	body := futureSlot()
	body["resource_id"] = resourceID
	_, created := doJSON(t, server, http.MethodPost, "/api/bookings", user.Token, body)
	id := created["data"].(map[string]any)["id"].(string)

	status, resp := doJSON(t, server, http.MethodPost, "/api/bookings/"+id+"/confirm", user.Token, nil)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "CONFIRMEE", resp["data"].(map[string]any)["status"])
}

func TestAPI_Returns409WhenResourceIsFullWithoutWaitlist(t *testing.T) {
	server, db := newTestServer(t)
	user := makeUser(t, db)
	resourceID := seedResource(t, db, 1)
	body := futureSlot()
	body["resource_id"] = resourceID

	_, first := doJSON(t, server, http.MethodPost, "/api/bookings", user.Token, body)
	firstID := first["data"].(map[string]any)["id"].(string)
	doJSON(t, server, http.MethodPost, "/api/bookings/"+firstID+"/confirm", user.Token, nil)

	status, resp := doJSON(t, server, http.MethodPost, "/api/bookings", user.Token, body)
	require.Equal(t, http.StatusConflict, status)
	require.Equal(t, "OverlappingBookingError", resp["error"])
}

func TestAPI_OffersWaitlistWithOptIn(t *testing.T) {
	server, db := newTestServer(t)
	user := makeUser(t, db)
	resourceID := seedResource(t, db, 1)
	body := futureSlot()
	body["resource_id"] = resourceID

	_, first := doJSON(t, server, http.MethodPost, "/api/bookings", user.Token, body)
	firstID := first["data"].(map[string]any)["id"].(string)
	doJSON(t, server, http.MethodPost, "/api/bookings/"+firstID+"/confirm", user.Token, nil)

	waitlistBody := futureSlot()
	waitlistBody["resource_id"] = resourceID
	waitlistBody["join_waitlist"] = true

	status, resp := doJSON(t, server, http.MethodPost, "/api/bookings", user.Token, waitlistBody)
	require.Equal(t, http.StatusCreated, status)
	require.Equal(t, true, resp["data"].(map[string]any)["waitlisted"])
}

func TestAPI_CancelsAndAutomaticallyPromotesWaitlist(t *testing.T) {
	server, db := newTestServer(t)
	alice := makeUser(t, db)
	bob := makeUser(t, db)
	resourceID := seedResource(t, db, 1)
	body := futureSlot()
	body["resource_id"] = resourceID

	_, aliceBooking := doJSON(t, server, http.MethodPost, "/api/bookings", alice.Token, body)
	aliceID := aliceBooking["data"].(map[string]any)["id"].(string)
	doJSON(t, server, http.MethodPost, "/api/bookings/"+aliceID+"/confirm", alice.Token, nil)

	waitlistBody := futureSlot()
	waitlistBody["resource_id"] = resourceID
	waitlistBody["join_waitlist"] = true
	_, bobBooking := doJSON(t, server, http.MethodPost, "/api/bookings", bob.Token, waitlistBody)
	bobID := bobBooking["data"].(map[string]any)["id"].(string)

	status, resp := doJSON(t, server, http.MethodPost, "/api/bookings/"+aliceID+"/cancel", alice.Token, nil)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "ANNULEE", resp["status"])
	require.Equal(t, false, resp["penalty_applied"])
	require.Equal(t, bobID, resp["promoted_booking_id"])
}

func TestAPI_ValidatesRequestTechnically(t *testing.T) {
	server, db := newTestServer(t)
	user := makeUser(t, db)

	status, resp := doJSON(t, server, http.MethodPost, "/api/bookings", user.Token, map[string]any{})
	require.Equal(t, http.StatusUnprocessableEntity, status)
	require.Equal(t, "ValidationError", resp["error"])
}

func TestAPI_TranslatesBusinessRuleViolationInto422(t *testing.T) {
	server, db := newTestServer(t)
	user := makeUser(t, db)
	resourceID := seedResource(t, db, 1)

	start := time.Now().UTC().AddDate(0, 0, -1).Truncate(time.Hour)
	status, resp := doJSON(t, server, http.MethodPost, "/api/bookings", user.Token, map[string]any{
		"resource_id": resourceID,
		"starts_at":   start.Format(time.RFC3339),
		"ends_at":     start.Add(time.Hour).Format(time.RFC3339),
	})
	require.Equal(t, http.StatusUnprocessableEntity, status)
	require.Equal(t, "BookingInThePastError", resp["error"])
}

func TestAPI_ListsAuthenticatedParticipantBookings(t *testing.T) {
	server, db := newTestServer(t)
	user := makeUser(t, db)
	resourceID := seedResource(t, db, 1)
	body := futureSlot()
	body["resource_id"] = resourceID
	doJSON(t, server, http.MethodPost, "/api/bookings", user.Token, body)

	status, resp := doJSON(t, server, http.MethodGet, "/api/bookings", user.Token, nil)
	require.Equal(t, http.StatusOK, status)
	require.Len(t, resp["data"].([]any), 1)
}
