package postgres_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"

	"github.com/xPiston/poc-hexa-go/internal/infrastructure/persistence/postgres"
	"github.com/xPiston/poc-hexa-go/internal/testsupport"
)

// testDB est partage par tous les tests de ce package : un seul conteneur
// PostgreSQL pour toute la suite (Testcontainers), chaque test nettoyant ses
// propres tables avant de s'executer.
var testDB *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	dsn, terminate, err := testsupport.StartPostgres(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	testDB, err = postgres.Open(dsn)
	if err != nil {
		terminate(ctx)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := postgres.Migrate(ctx, testDB); err != nil {
		testDB.Close()
		terminate(ctx)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	code := m.Run()

	testDB.Close()
	terminate(ctx)
	os.Exit(code)
}

func truncateAll(t *testing.T) {
	t.Helper()
	if _, err := testDB.Exec(`truncate table bookings, api_tokens, users, resources`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}
