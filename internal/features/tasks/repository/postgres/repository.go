package tasks

import pgpool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool"

type TasksRepository struct {
	pool pgpool.Pool
}

func NewTasksRepository(pool pgpool.Pool) *TasksRepository {
	return &TasksRepository{
		pool: pool,
	}
}
