package users

import postgrespool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool"

type UsersRepository struct {
	pool postgrespool.Pool
}

func NewUsersRepository(
	pool postgrespool.Pool,
) *UsersRepository {
	return &UsersRepository{
		pool: pool,
	}
}
