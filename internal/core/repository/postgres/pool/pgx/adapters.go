package pool

import (
	"errors"
	"fmt"

	pgpool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type pgxRows struct {
	pgx.Rows
}

type pgxRow struct {
	pgx.Row
}

func (r pgxRow) Scan(dest ...any) error {
	const (
		violatesForeignKeyErrCode = "23503"
	)

	err := r.Row.Scan(dest...)
	if err != nil {
		return mapErrors(err)
	}

	return nil
}

type pgxCommantTag struct {
	pgconn.CommandTag
}

func mapErrors(err error) error {
	const (
		violatesForeignKeyErrCode = "23503"
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return pgpool.ErrNoRows
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == violatesForeignKeyErrCode {
			return fmt.Errorf("%v: %w", err, pgpool.ErrViolatesForeignKey)
		}
	}

	return fmt.Errorf("%v: %w", err, pgpool.ErrUnknown)
}
