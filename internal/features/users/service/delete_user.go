package users

import "context"

func (s *UsersService) DeleteUser(
	ctx context.Context,
	id int,
) error {
	if err := validateUserID(id); err != nil {
		return err
	}

	return s.usersRepository.DeleteUser(ctx, id)
}
