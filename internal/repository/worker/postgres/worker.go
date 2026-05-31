package worker_postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
	"warehouse-worker-api/internal/repository/postgresutil"
)

type workerRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *workerRepo {
	return &workerRepo{db: db}
}

func (r *workerRepo) Create(ctx context.Context, worker *entity.Worker) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO workers (full_name, position, qualification_level, phone, hourly_rate, is_active)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`, worker.FullName, worker.Position, worker.QualificationLevel, worker.Phone, worker.HourlyRate, worker.IsActive).
		Scan(&worker.ID, &worker.CreatedAt, &worker.UpdatedAt)
	return postgresutil.MapErr(err, "create worker")
}

func (r *workerRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.Worker, error) {
	var worker entity.Worker
	err := r.db.QueryRow(ctx, `
		SELECT id, full_name, position, qualification_level, phone, hourly_rate, is_active, created_at, updated_at
		FROM workers
		WHERE id = $1
	`, id).Scan(&worker.ID, &worker.FullName, &worker.Position, &worker.QualificationLevel, &worker.Phone, &worker.HourlyRate, &worker.IsActive, &worker.CreatedAt, &worker.UpdatedAt)
	if err != nil {
		return nil, postgresutil.MapErr(err, "get worker")
	}
	return &worker, nil
}

func (r *workerRepo) GetAll(ctx context.Context) ([]entity.Worker, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, full_name, position, qualification_level, phone, hourly_rate, is_active, created_at, updated_at
		FROM workers
		ORDER BY full_name
	`)
	if err != nil {
		return nil, postgresutil.MapErr(err, "list workers")
	}
	defer rows.Close()

	workers, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entity.Worker])
	if err != nil {
		return nil, postgresutil.MapErr(err, "collect workers")
	}
	if workers == nil {
		return []entity.Worker{}, nil
	}
	return workers, nil
}

func (r *workerRepo) Update(ctx context.Context, worker *entity.Worker) error {
	err := r.db.QueryRow(ctx, `
		UPDATE workers
		SET full_name = $2, position = $3, qualification_level = $4, phone = $5, hourly_rate = $6, is_active = $7
		WHERE id = $1
		RETURNING updated_at
	`, worker.ID, worker.FullName, worker.Position, worker.QualificationLevel, worker.Phone, worker.HourlyRate, worker.IsActive).
		Scan(&worker.UpdatedAt)
	return postgresutil.MapErr(err, "update worker")
}

func (r *workerRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM workers WHERE id = $1`, id)
	if err != nil {
		return postgresutil.MapErr(err, "delete worker")
	}
	if tag.RowsAffected() == 0 {
		return customErr.ErrNotFound
	}
	return nil
}
