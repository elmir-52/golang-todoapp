package users

import "github.com/elmir-52/golang-todoapp/internal/core/domain"

type UserDTOResponse struct {
	ID          int     `json:"id"`
	Version     int     `json:"version"`
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

func userDTOFromDomain(user domain.User) UserDTOResponse {
	return UserDTOResponse{
		ID:          user.ID,
		Version:     user.Version,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}

func usersDTOFromDomains(userDomains []domain.User) []UserDTOResponse {
	usersDTO := make([]UserDTOResponse, 0, len(userDomains))

	for _, userDomain := range userDomains {
		usersDTO = append(usersDTO, userDTOFromDomain(userDomain))
	}

	return usersDTO
}
