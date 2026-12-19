package users

import (
	"context"
	"fmt"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
)

func (s *UsersService) GetUser(
	ctx context.Context,
	id int,
) (domain.User, error) {
	if err := validateUserID(id); err != nil {
		return domain.User{}, err
	}

	user, err := s.usersRepository.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}

func validateUserID(id int) error {
	if id <= 0 {
		return fmt.Errorf("id must be greater than zero: %w", coreerrors.ErrInvalidArgument)
	}

	return nil
}
