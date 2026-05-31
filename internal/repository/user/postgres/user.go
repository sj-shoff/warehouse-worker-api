package user_postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse-worker-api/internal/domain/entity"
	customErr "warehouse-worker-api/internal/domain/errors"
	"warehouse-worker-api/internal/repository/postgresutil"
)

type userRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *userRepo {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, user *entity.User) error {
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (username, password_hash, role, worker_id, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`, user.Username, user.PasswordHash, user.Role, user.WorkerID, user.IsActive).
		Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	return postgresutil.MapErr(err, "create user")
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	var user entity.User
	err := r.db.QueryRow(ctx, `
		SELECT id, username, password_hash, role, worker_id, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role, &user.WorkerID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, postgresutil.MapErr(err, "get user")
	}
	return &user, nil
}

func (r *userRepo) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user entity.User
	err := r.db.QueryRow(ctx, `
		SELECT id, username, password_hash, role, worker_id, is_active, created_at, updated_at
		FROM users
		WHERE username = $1
	`, username).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role, &user.WorkerID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, postgresutil.MapErr(err, "get user by username")
	}
	return &user, nil
}

func (r *userRepo) GetAll(ctx context.Context) ([]entity.User, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, username, password_hash, role, worker_id, is_active, created_at, updated_at
		FROM users
		ORDER BY username
	`)
	if err != nil {
		return nil, postgresutil.MapErr(err, "list users")
	}
	defer rows.Close()

	users, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entity.User])
	if err != nil {
		return nil, postgresutil.MapErr(err, "collect users")
	}
	if users == nil {
		return []entity.User{}, nil
	}
	return users, nil
}

func (r *userRepo) Update(ctx context.Context, user *entity.User) error {
	err := r.db.QueryRow(ctx, `
		UPDATE users
		SET username = $2, password_hash = $3, role = $4, worker_id = $5, is_active = $6
		WHERE id = $1
		RETURNING updated_at
	`, user.ID, user.Username, user.PasswordHash, user.Role, user.WorkerID, user.IsActive).Scan(&user.UpdatedAt)
	return postgresutil.MapErr(err, "update user")
}

func (r *userRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return postgresutil.MapErr(err, "delete user")
	}
	if tag.RowsAffected() == 0 {
		return customErr.ErrNotFound
	}
	return nil
}

func (r *userRepo) EnsureAdmin(ctx context.Context, username string, passwordHash string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO users (username, password_hash, role, is_active)
		VALUES ($1, $2, 'admin', TRUE)
		ON CONFLICT (username) DO NOTHING
	`, username, passwordHash)
	return postgresutil.MapErr(err, "ensure admin")
}
