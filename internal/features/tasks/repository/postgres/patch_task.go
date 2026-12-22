package tasks

import (
	"context"
	"errors"
	"fmt"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
	pgpool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool"
)

func (r *TasksRepository) PatchTask(
	ctx context.Context,
	id int,
	task domain.Task,
) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		UPDATE todoapp.tasks
		SET
			title = $1,
			description = $2,
			completed = $3,
			completed_at = $4,
			version = version + 1

		WHERE id = $5 AND version = $6

		RETURNING
			id,
			version,
			title,
			description,
			completed,
			created_at,
			completed_at,
			author_user_id;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Completed,
		task.CompletedAt,
		id,
		task.Version,
	)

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
			return domain.Task{}, fmt.Errorf(
				"task with id=%d concurrently accessed: %w",
				id,
				coreerrors.ErrConflict,
			)
		}

		return domain.Task{}, fmt.Errorf("scan task error: %w", err)
	}

	return taskDomainFromModel(taskModel), nil
}
