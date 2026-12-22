package tasks

import (
	"fmt"
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/request"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/response"
)

type GetTasksResponse []TaskDTOResponse

func (h *TasksHTTPHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(w, log)

	userID, limit, offset, err := getUserIDLimitOffset(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed get query params")
		return
	}

	taskDomains, err := h.tasksService.GetTasks(ctx, userID, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get tasks")
		return
	}

	tasksResponse := GetTasksResponse(taskDTOsFromDomains(taskDomains))
	responseHandler.JSONResponse(http.StatusOK, tasksResponse)
}

func getUserIDLimitOffset(r *http.Request) (*int, *int, *int, error) {
	const (
		userIDKey = "userId"
		limitKey  = "limit"
		offsetKey = "offset"
	)

	userID, err := request.GetIntQuery(r, userIDKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get userId query param: %w", err)
	}

	limit, err := request.GetIntQuery(r, limitKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get limit query param: %w", err)
	}

	offset, err := request.GetIntQuery(r, offsetKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get offset query param: %w", err)
	}

	return userID, limit, offset, nil
}
