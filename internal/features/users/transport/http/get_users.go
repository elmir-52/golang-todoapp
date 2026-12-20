package users

import (
	"fmt"
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/request"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/response"
)

type GetUsersResponse []UserDTOResponse

func (h *UsersHTTPHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(w, log)

	limit, offset, err := getLimitOffset(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get query params")
		return
	}

	usersDomains, err := h.usersService.GetUsers(ctx, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get users")
		return
	}

	usersResponse := GetUsersResponse(usersDTOFromDomains(usersDomains))
	responseHandler.JSONResponse(http.StatusOK, usersResponse)
}

func getLimitOffset(r *http.Request) (*int, *int, error) {
	const (
		limitKey  = "limit"
		offsetKey = "offset"
	)

	limit, err := request.GetIntQuery(r, limitKey)
	if err != nil {
		return nil, nil, fmt.Errorf("get limit query param: %w", err)
	}

	offset, err := request.GetIntQuery(r, offsetKey)
	if err != nil {
		return nil, nil, fmt.Errorf("get offset query param: %w", err)
	}

	return limit, offset, nil
}
