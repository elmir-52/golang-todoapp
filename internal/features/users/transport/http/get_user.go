package users

import (
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/request"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/response"
)

type GetUserResponse UserDTOResponse

func (h *UsersHTTPHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(w, log)

	userID, err := request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user ID path value")
		return
	}

	userDomain, err := h.usersService.GetUser(ctx, userID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user by ID")
		return
	}

	userResponse := GetUserResponse(userDTOFromDomain(userDomain))
	responseHandler.JSONResponse(http.StatusOK, userResponse)
}
