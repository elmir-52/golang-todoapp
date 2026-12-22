package tasks

import (
	"fmt"
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/request"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/response"
	httptypes "github.com/elmir-52/golang-todoapp/internal/core/transport/http/types"
)

type PathTaskRequest struct {
	Title       httptypes.Nullable[string] `json:"title"`
	Description httptypes.Nullable[string] `json:"description"`
	Completed   httptypes.Nullable[bool]   `json:"completed"`
}

func (r *PathTaskRequest) Validate() error {
	if r.Title.Set {
		if r.Title.Value == nil {
			return fmt.Errorf("Title can't be patched to NULL: %w", coreerrors.ErrInvalidArgument)
		}

		titleLen := len([]rune(*r.Title.Value))
		if titleLen < 1 || titleLen > 100 {
			return fmt.Errorf("Title length must be between 1 and 100")
		}
	}

	if r.Description.Set && r.Description.Value != nil {
		descriptionLen := len([]rune(*r.Description.Value))
		if descriptionLen < 1 || descriptionLen > 1000 {
			return fmt.Errorf("Description length must be between 1 and 1000")
		}
	}

	if r.Completed.Set {
		if r.Completed.Value == nil {
			return fmt.Errorf("Completed can't be patched to NULL")
		}
	}

	return nil
}

type PatchTaskResponse TaskDTOResponse

func (h *TasksHTTPHandler) PatchTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(w, log)

	taskID, err := request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get task ID path value")
		return
	}

	var taskRequest PathTaskRequest
	if err := request.DecodeAndValidateRequest(r, &taskRequest); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	taskPatch := taskPatchFromRequest(taskRequest)

	taskDomain, err := h.tasksService.PatchTask(ctx, taskID, taskPatch)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch task")
		return
	}

	taskResponse := PatchTaskResponse(taskDTOFromDomain(taskDomain))
	responseHandler.JSONResponse(http.StatusOK, taskResponse)
}

func taskPatchFromRequest(request PathTaskRequest) domain.TaskPatch {
	return domain.NewTaskPatch(
		request.Title.ToDomain(),
		request.Description.ToDomain(),
		request.Completed.ToDomain(),
	)
}
