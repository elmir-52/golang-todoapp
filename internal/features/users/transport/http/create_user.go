package users

import (
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/request"
	httpresponse "github.com/elmir-52/golang-todoapp/internal/core/transport/http/response"
)

type CreateUserRequest struct {
	FullName    string  `json:"fullName"    validate:"required,min=3,max=100"`
	PhoneNumber *string `json:"phoneNumber" validate:"omitempty,min=10,max=15,startswith=+"`
}

type CreateUserResponse UserDTOResponse

func (h *UsersHTTPHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := httpresponse.NewHTTPResponseHandler(w, log)

	var userRequest CreateUserRequest
	if err := request.DecodeAndValidateRequest(r, &userRequest); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	userDomain := userDomainFromDTO(userRequest)
	userDomain, err := h.usersService.CreateUser(ctx, userDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")
		return
	}

	userResponse := CreateUserResponse(userDTOFromDomain(userDomain))
	responseHandler.JSONResponse(http.StatusCreated, userResponse)
}

func userDomainFromDTO(dto CreateUserRequest) domain.User {
	return domain.NewUserUninitialized(
		dto.FullName,
		dto.PhoneNumber,
	)
}
