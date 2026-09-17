package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/xPiston/poc-hexa-go/internal/domain/booking"
)

type ResourceRepository struct {
	db *sql.DB
}

func NewResourceRepository(db *sql.DB) *ResourceRepository {
	return &ResourceRepository{db: db}
}

func (r *ResourceRepository) OfID(ctx context.Context, id booking.ResourceID) (*booking.Resource, error) {
	row := r.db.QueryRowContext(ctx, `select id, name, capacity from resources where id = $1`, id.String())
	res, err := scanResource(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return res, err
}

// Insert persiste une ressource directement (pas de mise a jour, pas de
// verification prealable) : reserve au seed de demo, comme le fait la version
// Symfony en inserant un ResourceRecord "a la main" hors du domaine.
func (r *ResourceRepository) Insert(ctx context.Context, res *booking.Resource) error {
	_, err := r.db.ExecContext(ctx, `insert into resources (id, name, capacity) values ($1, $2, $3)`,
		res.ID().String(), res.Name(), res.Capacity())
	if err != nil {
		return fmt.Errorf("postgres: creation de la ressource %s: %w", res.Name(), err)
	}
	return nil
}

// Count renvoie le nombre de ressources presentes (utilise pour decider si le
// seed de demo doit s'executer).
func (r *ResourceRepository) Count(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `select count(*) from resources`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("postgres: comptage des ressources: %w", err)
	}
	return count, nil
}

func (r *ResourceRepository) All(ctx context.Context) ([]*booking.Resource, error) {
	rows, err := r.db.QueryContext(ctx, `select id, name, capacity from resources order by name asc`)
	if err != nil {
		return nil, fmt.Errorf("postgres: requete ressources: %w", err)
	}
	defer rows.Close()

	result := make([]*booking.Resource, 0)
	for rows.Next() {
		res, err := scanResource(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, res)
	}
	return result, rows.Err()
}

func scanResource(row rowScanner) (*booking.Resource, error) {
	var id, name string
	var capacity int

	if err := row.Scan(&id, &name, &capacity); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("postgres: lecture d'une ressource: %w", err)
	}

	resourceID, err := booking.ParseResourceID(id)
	if err != nil {
		return nil, err
	}
	return booking.NewResource(resourceID, name, capacity)
}
