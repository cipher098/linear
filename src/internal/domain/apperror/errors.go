package apperror

import "errors"

// Sentinel errors used across the application.
var (
	ErrNotFound       = errors.New("not found")
	ErrConflict       = errors.New("conflict")
	ErrBadRequest     = errors.New("bad request")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrUnprocessable  = errors.New("unprocessable entity")
	ErrTooManyRequest = errors.New("too many requests")
	ErrInternal       = errors.New("internal server error")
)

// AppError wraps a sentinel error with a human-readable message.
type AppError struct {
	Err     error
	Message string
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Err.Error()
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates a new AppError.
func New(sentinel error, message string) *AppError {
	return &AppError{Err: sentinel, Message: message}
}

// Is checks if the target error is the same as the AppError's sentinel.
func Is(err, target error) bool {
	return errors.Is(err, target)
}
