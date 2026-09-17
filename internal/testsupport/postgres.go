// Package testsupport fournit un PostgreSQL jetable (Testcontainers) pour les
// tests d'integration et de contrat API, exactement comme les Dev Services
// Quarkus / le SQLite ephemere Symfony : aucune base a lancer/gerer a la main
// pour faire tourner la suite de tests.
package testsupport

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/xPiston/poc-hexa-go/internal/infrastructure/persistence/postgres"
)

// StartPostgres demarre un conteneur PostgreSQL et renvoie sa chaine de
// connexion ainsi qu'une fonction d'arret. Utilisable depuis un TestMain, qui
// ne dispose pas d'un *testing.T (voir NewPostgres pour l'usage courant dans
// un test).
func StartPostgres(ctx context.Context) (dsn string, terminate func(context.Context) error, err error) {
	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("app"),
		tcpostgres.WithUsername("app"),
		tcpostgres.WithPassword("secret"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return "", nil, fmt.Errorf("testsupport: demarrage de PostgreSQL: %w", err)
	}

	dsn, err = container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = container.Terminate(ctx)
		return "", nil, fmt.Errorf("testsupport: chaine de connexion: %w", err)
	}

	terminate = func(ctx context.Context) error {
		return container.Terminate(ctx)
	}
	return dsn, terminate, nil
}

// NewPostgres demarre un conteneur PostgreSQL, applique les migrations et
// renvoie une connexion *sql.DB. Le conteneur et la connexion sont fermes
// automatiquement a la fin du test (t.Cleanup).
func NewPostgres(t *testing.T) *sql.DB {
	t.Helper()

	ctx := context.Background()

	dsn, terminate, err := StartPostgres(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := terminate(context.Background()); err != nil {
			t.Logf("testsupport: arret de PostgreSQL: %v", err)
		}
	})

	db, err := postgres.Open(dsn)
	if err != nil {
		t.Fatalf("testsupport: ouverture de la connexion: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := postgres.Migrate(ctx, db); err != nil {
		t.Fatalf("testsupport: migration: %v", err)
	}

	return db
}
