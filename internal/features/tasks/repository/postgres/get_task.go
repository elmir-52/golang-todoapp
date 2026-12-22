package tasks

import (
	"context"
	"errors"
	"fmt"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
	pgpool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool"
)

func (r TasksRepository) GetTask(
	ctx context.Context,
	id int,
) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT
			id,
			version,
			title,
			description,
			completed,
			created_at,
			completed_at,
			author_user_id
		FROM todoapp.tasks
		WHERE id = $1;
	`

	row := r.pool.QueryRow(ctx, query, id)

	var taskModel TaskModel
	err := row.Scan(
		&taskModel.ID,
		&taskModel.Version,
		&taskModel.Title,
		&taskModel.Description,
		&taskModel.Completed,
		&taskModel.CreatedAt,
		&taskModel.CompletedAt,
		&taskModel.AuthorUserID,
	)
	if err != nil {
		if errors.Is(err, pgpool.ErrNoRows) {
			return domain.Task{}, fmt.Errorf("task with id=%d: %w", id, coreerrors.ErrNotFound)
		}

		return domain.Task{}, fmt.Errorf("scan task error: %w", err)
	}

	return taskDomainFromModel(taskModel), nil
}
