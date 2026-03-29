package contextkey

// contextKey is an unexported type to prevent collisions.
type contextKey string

const (
	// UserIDKey is the context key for the authenticated user's ID.
	UserIDKey contextKey = "user_id"
	// UserEmailKey is the context key for the authenticated user's email.
	UserEmailKey contextKey = "user_email"
	// TokenIDKey is the context key for the JWT token ID.
	TokenIDKey contextKey = "token_id"
)
