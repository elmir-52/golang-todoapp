package tasks

import (
	"context"
	"fmt"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
)

func (s *TasksService) GetTasks(
	ctx context.Context,
	userID *int,
	limit *int,
	offset *int,
) ([]domain.Task, error) {
	if err := validateLimitOffset(limit, offset); err != nil {
		return nil, err
	}

	tasks, err := s.tasksRepository.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func validateLimitOffset(limit *int, offset *int) error {
	if limit != nil && *limit < 0 {
		return fmt.Errorf("limit must be non-negative: %w", coreerrors.ErrInvalidArgument)
	}

	if limit != nil && *limit > 100 {
		return fmt.Errorf(
			"limit must be less than or equal to 100: %w",
			coreerrors.ErrInvalidArgument,
		)
	}

	if offset != nil && *offset < 0 {
		return fmt.Errorf("offset must be non-negative: %w", coreerrors.ErrInvalidArgument)
	}

	return nil
}
