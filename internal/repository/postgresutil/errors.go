package postgresutil

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	customErr "warehouse-worker-api/internal/domain/errors"
)

func MapErr(err error, action string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return customErr.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "P0001" && strings.Contains(pgErr.Message, "cannot_delete_worker_with_references") {
			return customErr.ErrWorkerHasReferences
		}
		if pgErr.Code == "23503" || pgErr.Code == "23505" || pgErr.Code == "23514" || pgErr.Code == "22007" {
			return fmt.Errorf("%w: %s", customErr.ErrInvalidInput, pgErr.Message)
		}
	}

	return fmt.Errorf("%w: %s: %v", customErr.ErrDatabase, action, err)
}
