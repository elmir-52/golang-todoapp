package statistics

import (
	"fmt"
	"net/http"
	"time"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/request"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/response"
)

type GetStatisticsResponse struct {
	TasksCreated               int      `json:"tasksCreated"`
	TasksCompleted             int      `json:"tasksCompleted"`
	TasksCompletedRate         *float64 `json:"tasksCompletedRate"`
	TasksAverageCompletionTime *string  `json:"tasksAverageCompletionTime"`
}

func (h *StatisticsHTTPHandler) GetStatistics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(w, log)

	userID, from, to, err := getUserIDFromTo(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get query params")
		return
	}

	statisticsDomain, err := h.statisticsService.GetStatistics(ctx, userID, from, to)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get statistics")
		return
	}

	statisticsResponse := statisticsDTOFromDomain(statisticsDomain)
	responseHandler.JSONResponse(http.StatusOK, statisticsResponse)
}

func statisticsDTOFromDomain(statistics domain.Statistics) GetStatisticsResponse {
	var avgTime *string

	if statistics.TasksAverageCompletionTime != nil {
		duration := statistics.TasksAverageCompletionTime.String()
		avgTime = &duration
	}

	return GetStatisticsResponse{
		TasksCreated:               statistics.TasksCreated,
		TasksCompleted:             statistics.TasksCompleted,
		TasksCompletedRate:         statistics.TasksCompletedRate,
		TasksAverageCompletionTime: avgTime,
	}
}

func getUserIDFromTo(r *http.Request) (*int, *time.Time, *time.Time, error) {
	const (
		userIDKey = "userId"
		fromKey   = "from"
		toKey     = "to"
	)

	userID, err := request.GetIntQuery(r, userIDKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get 'userId' param: %w", err)
	}

	from, err := request.GetDateQuery(r, fromKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get 'from' param: %w", err)
	}

	to, err := request.GetDateQuery(r, toKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to get 'to' param: %w", err)
	}

	return userID, from, to, nil
}
