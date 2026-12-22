package users

import (
	"fmt"

	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
)

func validateUserID(id int) error {
	if id <= 0 {
		return fmt.Errorf("id must be greater than zero: %w", coreerrors.ErrInvalidArgument)
	}

	return nil
}
