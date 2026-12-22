package tasks

import pgpool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool"

type TasksReository struct {
	pool pgpool.Pool
}

func NewTasksRepository(pool pgpool.Pool) *TasksReository {
	return &TasksReository{
		pool: pool,
	}
}
