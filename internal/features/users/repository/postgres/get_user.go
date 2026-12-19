package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	coreerros "github.com/elmir-52/golang-todoapp/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) GetUser(
	ctx context.Context,
	id int,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT id, version, full_name, phone_number
		FROM todoapp.users
		WHERE id = $1;
	`

	row := r.pool.QueryRow(ctx, query, id)

	var userModel UserModel
	err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with id=%d: %w", id, coreerros.ErrNotFound)
		}

		return domain.User{}, fmt.Errorf("user scan: %w", err)
	}

	return userDomainFromModel(userModel), nil
}
