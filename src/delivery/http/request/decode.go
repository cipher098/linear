package request

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/gothi/linear/src/internal/domain/apperror"
)

var validate = validator.New()

// Decode JSON-decodes the request body into v and validates it.
func Decode(r *http.Request, v interface{}) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return apperror.New(apperror.ErrBadRequest, "invalid JSON: "+err.Error())
	}
	if err := validate.Struct(v); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return apperror.New(apperror.ErrUnprocessable, ve[0].Translate(nil))
		}
		return apperror.New(apperror.ErrUnprocessable, err.Error())
	}
	return nil
}
