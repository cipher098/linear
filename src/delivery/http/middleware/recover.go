package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/delivery/http/response"
)

// Recover returns a middleware that recovers from panics.
func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recovered", slog.Any("panic", rec))
					response.Error(w, apperror.New(apperror.ErrInternal, "internal server error"))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
