package users

import "github.com/elmir-52/golang-todoapp/internal/core/domain"

type UserModel struct {
	ID          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func userDomainFromModel(userModel UserModel) domain.User {
	return domain.NewUser(
		userModel.ID,
		userModel.Version,
		userModel.FullName,
		userModel.PhoneNumber,
	)
}

func userDomainsFromModels(userModels []UserModel) []domain.User {
	usersDomains := make([]domain.User, len(userModels))

	for i, userModel := range userModels {
		usersDomains[i] = userDomainFromModel(userModel)
	}

	return usersDomains
}
