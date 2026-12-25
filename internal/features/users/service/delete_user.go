package users

import "context"

func (s *UsersService) DeleteUser(
	ctx context.Context,
	id int,
) error {
	return s.usersRepository.DeleteUser(ctx, id)
}
