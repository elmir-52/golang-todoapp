package users

import (
	"context"
	"fmt"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	coreerros "github.com/elmir-52/golang-todoapp/internal/core/errors"
)

func (s *UsersService) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]domain.User, error) {
	if err := validateLimitOffset(limit, offset); err != nil {
		return nil, err
	}

	users, err := s.usersRepository.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func validateLimitOffset(limit *int, offset *int) error {
	if limit != nil && *limit < 0 {
		return fmt.Errorf("limit must be a positive integer: %w", coreerros.ErrInvalidArgument)
	}

	if limit != nil && *limit > 100 {
		return fmt.Errorf(
			"limit must be less than or equal to 100: %w",
			coreerros.ErrInvalidArgument,
		)
	}

	if offset != nil && *offset < 0 {
		return fmt.Errorf("offset must be a positive integer: %w", coreerros.ErrInvalidArgument)
	}

	return nil
}
