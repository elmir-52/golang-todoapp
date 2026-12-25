package statistics

import (
	"context"
	"fmt"
	"time"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
)

func (s *StatisticsService) GetStatistics(
	ctx context.Context,
	userID *int,
	from *time.Time,
	to *time.Time,
) (domain.Statistics, error) {
	if from != nil && to != nil {
		if to.Before(*from) || to.Equal(*from) {
			return domain.Statistics{}, fmt.Errorf(
				"'to' must be after 'from': %w",
				coreerrors.ErrInvalidArgument,
			)
		}
	}

	tasks, err := s.statisticsRepository.GetTasks(ctx, userID, from, to)
	if err != nil {
		return domain.Statistics{}, err
	}

	statistics := domain.CalcStatistics(tasks)
	return statistics, nil
}
