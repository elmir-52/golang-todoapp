package users

import pgpool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool"

type UsersRepository struct {
	pool pgpool.Pool
}

func NewUsersRepository(
	pool pgpool.Pool,
) *UsersRepository {
	return &UsersRepository{
		pool: pool,
	}
}
