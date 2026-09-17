package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/xPiston/poc-hexa-go/internal/infrastructure/security"
)

// UserRow est le detail de persistance d'un compte utilisateur (concern
// SECURITE, couche infrastructure). Il porte un AttendeeID UUID stable,
// expose au domaine comme booking.AttendeeID : le coeur metier ne connait
// jamais un "compte utilisateur", seulement un identifiant opaque.
type UserRow struct {
	ID           string
	AttendeeID   string
	Email        string
	Name         string
	PasswordHash string
}

type Users struct {
	db *sql.DB
}

func NewUsers(db *sql.DB) *Users {
	return &Users{db: db}
}

func (u *Users) ByEmail(ctx context.Context, email string) (*UserRow, error) {
	row := u.db.QueryRowContext(ctx, `select id, attendee_id, email, name, password from users where email = $1`, email)

	var record UserRow
	if err := row.Scan(&record.ID, &record.AttendeeID, &record.Email, &record.Name, &record.PasswordHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("postgres: lecture de l'utilisateur %s: %w", email, err)
	}
	return &record, nil
}

func (u *Users) Insert(ctx context.Context, record UserRow) error {
	_, err := u.db.ExecContext(ctx,
		`insert into users (id, attendee_id, email, name, password) values ($1, $2, $3, $4, $5)`,
		record.ID, record.AttendeeID, record.Email, record.Name, record.PasswordHash,
	)
	if err != nil {
		return fmt.Errorf("postgres: creation de l'utilisateur %s: %w", record.Email, err)
	}
	return nil
}

func (u *Users) CreateToken(ctx context.Context, token, userID string) error {
	_, err := u.db.ExecContext(ctx, `insert into api_tokens (token, user_id, created_at) values ($1, $2, $3)`, token, userID, time.Now())
	if err != nil {
		return fmt.Errorf("postgres: creation du jeton: %w", err)
	}
	return nil
}

func (u *Users) DeleteToken(ctx context.Context, token string) error {
	_, err := u.db.ExecContext(ctx, `delete from api_tokens where token = $1`, token)
	if err != nil {
		return fmt.Errorf("postgres: suppression du jeton: %w", err)
	}
	return nil
}

// TokenAuthenticator implemente security.TokenAuthenticator : il traduit un
// jeton Bearer en identite en le resolvant contre api_tokens/users.
type TokenAuthenticator struct {
	db *sql.DB
}

func NewTokenAuthenticator(db *sql.DB) *TokenAuthenticator {
	return &TokenAuthenticator{db: db}
}

func (a *TokenAuthenticator) Authenticate(ctx context.Context, token string) (*security.AuthenticatedUser, error) {
	const query = `
		select u.id, u.attendee_id, u.email, u.name
		from api_tokens t join users u on u.id = t.user_id
		where t.token = $1
	`
	row := a.db.QueryRowContext(ctx, query, token)

	var user security.AuthenticatedUser
	if err := row.Scan(&user.ID, &user.AttendeeID, &user.Email, &user.Name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("postgres: authentification par jeton: %w", err)
	}
	return &user, nil
}
