package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/delivery/http/response"
	"github.com/gothi/linear/src/pkg/contextkey"
)

// Auth returns a middleware that validates JWT access tokens.
func Auth(tokenSvc port.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Error(w, apperror.New(apperror.ErrUnauthorized, "missing authorization header"))
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				response.Error(w, apperror.New(apperror.ErrUnauthorized, "invalid authorization header format"))
				return
			}

			userID, email, err := tokenSvc.ValidateAccessToken(parts[1])
			if err != nil {
				response.Error(w, apperror.New(apperror.ErrUnauthorized, "invalid or expired token"))
				return
			}

			ctx := context.WithValue(r.Context(), contextkey.UserIDKey, userID)
			ctx = context.WithValue(ctx, contextkey.UserEmailKey, email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFrom extracts the user ID from the context.
func UserIDFrom(ctx context.Context) string {
	v, _ := ctx.Value(contextkey.UserIDKey).(string)
	return v
}
