package users

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/elmir-52/golang-todoapp/internal/core/domain"
	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/request"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/response"
	httptypes "github.com/elmir-52/golang-todoapp/internal/core/transport/http/types"
)

type PatchUserRequest struct {
	FullName    httptypes.Nulable[string] `json:"fullName"`
	PhoneNumber httptypes.Nulable[string] `json:"phoneNumber"`
}

func (r *PatchUserRequest) Validate() error {
	if r.FullName.Set {
		if r.FullName.Value == nil {
			return fmt.Errorf("FullName can't be patched to NULL")
		}

		fullNameLength := len([]rune(*r.FullName.Value))
		if fullNameLength < 3 || fullNameLength > 100 {
			return fmt.Errorf("FullName length must be between 3 and 100")
		}
	}

	if r.PhoneNumber.Set && r.PhoneNumber.Value != nil {
		phoneNumberLength := len([]rune(*r.PhoneNumber.Value))
		if phoneNumberLength < 10 || phoneNumberLength > 15 {
			return fmt.Errorf("PhoneNumber length must be between 10 and 15")
		}

		re := regexp.MustCompile(`^\+[0-9]+$`)
		if !re.MatchString(*r.PhoneNumber.Value) {
			return fmt.Errorf("PhoneNumber invalid format: %w", coreerrors.ErrInvalidArgument)
		}
	}

	return nil
}

type PatchUserResponse UserDTOResponse

func (h *UsersHTTPHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(w, log)

	userID, err := request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get 'id' path value")
		return
	}

	var userRequest PatchUserRequest
	if err := request.DecodeAndValidateRequest(r, &userRequest); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	userPatch := userPatchFromRequest(userRequest)
	userDoamin, err := h.usersService.PatchUser(ctx, userID, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch user")
		return
	}

	userResponse := PatchUserResponse(userDTOFromDomain(userDoamin))
	responseHandler.JSONResponse(http.StatusOK, userResponse)
}

func userPatchFromRequest(request PatchUserRequest) domain.UserPatch {
	return domain.UserPatch{
		FullName:    request.FullName.ToDomain(),
		PhoneNumber: request.PhoneNumber.ToDomain(),
	}
}
