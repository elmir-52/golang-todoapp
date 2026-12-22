package users

import (
	"context"
	"fmt"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
)

func (s *UsersService) PatchUser(
	ctx context.Context,
	id int,
	patch domain.UserPatch,
) (domain.User, error) {
	if err := validateUserID(id); err != nil {
		return domain.User{}, err
	}

	user, err := s.usersRepository.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, err
	}

	if err := user.ApplyPatch(patch); err != nil {
		return domain.User{}, err
	}

	patchedUser, err := s.usersRepository.PatchUser(ctx, id, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("apply user patch: %w", err)
	}

	return patchedUser, nil
}
