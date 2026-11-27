package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

var requestValidator = validator.New()

type validateble interface {
	Validate() error
}

// DecodeAndValidate декодирует JSON-тело в dest и валидирует его
// через Validate() или struct-теги; ошибка оборачивается в ErrInvalidRequest.
func DecodeAndValidate[T any](r *http.Request, dest T) error {
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		return fmt.Errorf("failed to decode request body: %v: %w", err, ErrInvalidRequest)
	}

	var err error

	v, ok := any(dest).(validateble)
	if ok {
		err = v.Validate()
	} else {
		err = requestValidator.Struct(dest)
	}

	if err != nil {
		return fmt.Errorf(
			"failed to validate request body: %v: %w",
			err,
			ErrInvalidRequest,
		)
	}

	return nil
}
