// Package postgres fournit les adapters sortants PostgreSQL des ports de
// persistance. Interchangeable avec le package memory (meme interface,
// techno de persistance differente) : c'est la preuve d'interchangeabilite
// du port.
package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" pour database/sql

	"github.com/xPiston/poc-hexa-go/migrations"
)

// Open ouvre une connexion PostgreSQL via database/sql (driver pgx).
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: ouverture de la connexion: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("postgres: ping: %w", err)
	}
	return db, nil
}

// Migrate applique les fichiers SQL embarques (migrations/*.sql) qui ne l'ont
// pas encore ete, par ordre alphabetique. Idempotent : chaque fichier applique
// est trace dans la table schema_migrations, comme le ferait Flyway ou
// Doctrine Migrations, sans tirer de dependance externe pour autant.
func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `
		create table if not exists schema_migrations (
			version text primary key,
			applied_at timestamptz not null default now()
		)
	`); err != nil {
		return fmt.Errorf("postgres: creation de schema_migrations: %w", err)
	}

	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		return fmt.Errorf("postgres: lecture des migrations embarquees: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		applied, err := isApplied(ctx, db, name)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		if err := applyMigration(ctx, db, name); err != nil {
			return fmt.Errorf("postgres: migration %s: %w", name, err)
		}
	}

	return nil
}

func isApplied(ctx context.Context, db *sql.DB, version string) (bool, error) {
	var exists bool
	err := db.QueryRowContext(ctx, `select exists(select 1 from schema_migrations where version = $1)`, version).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("postgres: verification de la migration %s: %w", version, err)
	}
	return exists, nil
}

func applyMigration(ctx context.Context, db *sql.DB, version string) error {
	content, err := migrations.FS.ReadFile(version)
	if err != nil {
		return fmt.Errorf("lecture du fichier: %w", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("ouverture de la transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, string(content)); err != nil {
		return fmt.Errorf("execution du script: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `insert into schema_migrations (version) values ($1)`, version); err != nil {
		return fmt.Errorf("enregistrement de la version: %w", err)
	}

	return tx.Commit()
}
