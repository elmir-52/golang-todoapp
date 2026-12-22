package request

import (
	"fmt"
	"net/http"
	"strconv"

	coreerrors "github.com/elmir-52/golang-todoapp/internal/core/errors"
)

func GetIntQuery(r *http.Request, key string) (*int, error) {
	param := r.URL.Query().Get(key)
	if param == "" {
		return nil, nil
	}

	val, err := strconv.Atoi(param)
	if err != nil {
		return nil, fmt.Errorf(
			"param=%s by key=%s not a valid integer: %v: %w",
			param,
			key,
			err,
			coreerrors.ErrInvalidArgument,
		)
	}

	return &val, nil
}
