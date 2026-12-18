package usershttp

import (
	"encoding/json"
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
)

type CreateUserRequest struct {
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

type CreateUserResponse struct {
	ID          int     `json:"id"`
	Version     int     `json:"version"`
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

func (h *UsersHTTPHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())
	log.Debug("hello world!")

	var user CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {

	}

	w.WriteHeader(http.StatusOK)
}
