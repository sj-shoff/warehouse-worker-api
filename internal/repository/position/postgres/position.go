package position_postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
	"warehouse-worker-api/internal/repository/postgresutil"
)

type positionRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *positionRepo {
	return &positionRepo{db: db}
}

func (r *positionRepo) Create(ctx context.Context, position *entity.Position) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO positions (name, description)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`, position.Name, position.Description).Scan(&position.ID, &position.CreatedAt, &position.UpdatedAt)
	return postgresutil.MapErr(err, "create position")
}

func (r *positionRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.Position, error) {
	var position entity.Position
	err := r.db.QueryRow(ctx, `
		SELECT id, name, description, created_at, updated_at
		FROM positions
		WHERE id = $1
	`, id).Scan(&position.ID, &position.Name, &position.Description, &position.CreatedAt, &position.UpdatedAt)
	if err != nil {
		return nil, postgresutil.MapErr(err, "get position")
	}
	return &position, nil
}

func (r *positionRepo) GetAll(ctx context.Context) ([]entity.Position, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, created_at, updated_at
		FROM positions
		ORDER BY name
	`)
	if err != nil {
		return nil, postgresutil.MapErr(err, "list positions")
	}
	defer rows.Close()

	positions, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entity.Position])
	if err != nil {
		return nil, postgresutil.MapErr(err, "collect positions")
	}
	if positions == nil {
		return []entity.Position{}, nil
	}
	return positions, nil
}

func (r *positionRepo) Update(ctx context.Context, position *entity.Position) error {
	err := r.db.QueryRow(ctx, `
		UPDATE positions
		SET name = $2, description = $3
		WHERE id = $1
		RETURNING updated_at
	`, position.ID, position.Name, position.Description).Scan(&position.UpdatedAt)
	return postgresutil.MapErr(err, "update position")
}

func (r *positionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM positions WHERE id = $1`, id)
	if err != nil {
		return postgresutil.MapErr(err, "delete position")
	}
	if tag.RowsAffected() == 0 {
		return customErr.ErrNotFound
	}
	return nil
}
