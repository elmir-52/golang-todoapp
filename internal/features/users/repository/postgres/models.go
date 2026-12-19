package users

import "github.com/elmir-52/golang-todoapp/internal/core/domain"

type UserModel struct {
	ID          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func userDomainFromModel(model UserModel) domain.User {
	return domain.NewUser(
		model.ID,
		model.Version,
		model.FullName,
		model.PhoneNumber,
	)
}

func userDomainsFromModels(userModels []UserModel) []domain.User {
	usersDomains := make([]domain.User, 0, len(userModels))

	for _, userModel := range userModels {
		usersDomains = append(usersDomains, userDomainFromModel(userModel))
	}

	return usersDomains
}
