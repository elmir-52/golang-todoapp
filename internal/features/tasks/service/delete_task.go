package tasks

import "context"

func (s *TasksService) DeleteTask(
	ctx context.Context,
	id int,
) error {
	return s.tasksRepository.DeleteTask(ctx, id)
}
