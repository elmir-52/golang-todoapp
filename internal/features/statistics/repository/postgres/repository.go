package statistics

import pgpool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool"

type StatisticsRepository struct {
	pool pgpool.Pool
}

func NewStatisticsRepository(pool pgpool.Pool) *StatisticsRepository {
	return &StatisticsRepository{
		pool: pool,
	}
}
