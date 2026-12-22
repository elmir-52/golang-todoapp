package tasks

import (
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/request"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/response"
)

type GetTaskResponse TaskDTOResponse

func (h *TasksHTTPHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(w, log)

	taskID, err := request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get task ID path value")
		return
	}

	taskDomain, err := h.tasksService.GetTask(ctx, taskID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get task by ID")
		return
	}

	taskResponse := GetTaskResponse(taskDTOFromDomain(taskDomain))
	responseHandler.JSONResponse(http.StatusOK, taskResponse)
}
