package postgres

import (
	"errors"
	"fmt"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/jackc/pgx/v5/pgconn"
)

// mapPgError converts pgx errors to app errors.
func mapPgError(err error, op string) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			return apperror.New(apperror.ErrConflict, fmt.Sprintf("%s: already exists", op))
		case "23503": // foreign_key_violation
			return apperror.New(apperror.ErrBadRequest, fmt.Sprintf("%s: referenced record not found", op))
		}
	}
	return fmt.Errorf("%s: %w", op, err)
}
