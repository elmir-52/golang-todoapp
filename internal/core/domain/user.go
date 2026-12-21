package domain

import (
	"fmt"
	"regexp"

	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
)

var (
	RegexpPhoneNumber = regexp.MustCompile(`^\+[0-9]+$`)
)

type User struct {
	ID          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func NewUser(
	id int,
	version int,
	fullName string,
	phoneNumber *string,
) User {
	return User{
		ID:          id,
		Version:     version,
		FullName:    fullName,
		PhoneNumber: phoneNumber,
	}
}

func NewUserUninitialized(
	fullName string,
	phonenUmber *string,
) User {
	return NewUser(
		UninitializedID,
		UninitializedVersion,
		fullName,
		phonenUmber,
	)
}

func (u User) Validate() error {
	fullNameLen := len([]rune(u.FullName))

	if fullNameLen < 3 || fullNameLen > 100 {
		return fmt.Errorf(
			"FullName length must be between 3 and 100: %w",
			coreerrors.ErrInvalidArgument,
		)
	}

	if u.PhoneNumber != nil {
		phoneNumberLen := len([]rune(*u.PhoneNumber))

		if phoneNumberLen < 10 || phoneNumberLen > 15 {
			return fmt.Errorf(
				"PhoneNumber length must be between 10 and 15: %w",
				coreerrors.ErrInvalidArgument,
			)
		}

		if !RegexpPhoneNumber.MatchString(*u.PhoneNumber) {
			return fmt.Errorf(
				"invalid PhoneNumber format: %w",
				coreerrors.ErrInvalidArgument,
			)
		}
	}

	return nil
}

type UserPatch struct {
	FullName    Nullable[string]
	PhoneNumber Nullable[string]
}

func NewUserPatch(fullName Nullable[string], phoneNumber Nullable[string]) UserPatch {
	return UserPatch{
		FullName:    fullName,
		PhoneNumber: phoneNumber,
	}
}

func (p *UserPatch) Validate() error {
	if p.FullName.Set && p.FullName.Value == nil {
		return fmt.Errorf("FullName can't be patched to NULL: %w", coreerrors.ErrInvalidArgument)
	}

	return nil
}

func (u *User) ApplyPatch(userPatch UserPatch) error {
	if err := userPatch.Validate(); err != nil {
		return fmt.Errorf("validate user patch: %w", err)
	}

	tmp := *u

	if userPatch.FullName.Set {
		tmp.FullName = *userPatch.FullName.Value
	}

	if userPatch.PhoneNumber.Set {
		tmp.PhoneNumber = userPatch.PhoneNumber.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched user: %w", err)
	}

	*u = tmp
	return nil
}
