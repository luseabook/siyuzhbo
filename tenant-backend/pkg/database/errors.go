package database

import (
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// IsTableNotExistError check if the error is "relation does not exist"
func IsTableNotExistError(err error) bool {
	if err == nil {
		return false
	}
	// Check for pgx error
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// PostgreSQL error code 42P01 is "undefined_table"
		return pgErr.Code == "42P01"
	}
	// Fallback to checking error message (for when using other drivers or wrapped errors)
	return strings.Contains(err.Error(), "relation") && strings.Contains(err.Error(), "does not exist")
}
