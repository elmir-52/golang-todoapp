package tasks

import (
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/request"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/response"
)

type CreateTaskRequest struct {
	Title        string  `json:"title"        validate:"required,min=1,max=100"`
	Description  *string `json:"description"  validate:"omitempty,min=1,max=1000"`
	AuthorUserID int     `json:"authorUserId" validate:"required"`
}

type CreateTaskResponse TaskDTOResponse

func (h *TasksHTTPHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(w, log)

	var taskRequest CreateTaskRequest
	if err := request.DecodeAndValidateRequest(r, &taskRequest); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	taskDomain := taskDomainFromDTO(taskRequest)

	taskDomain, err := h.tasksService.CreateTask(ctx, taskDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create task")
		return
	}

	taskResponse := CreateTaskResponse(taskDTOFromDomain(taskDomain))
	responseHandler.JSONResponse(http.StatusCreated, taskResponse)
}

func taskDomainFromDTO(dto CreateTaskRequest) domain.Task {
	return domain.NewTaskUninitialized(
		dto.Title,
		dto.Description,
		dto.AuthorUserID,
	)
}
