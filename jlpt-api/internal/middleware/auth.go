package middleware

import (
	"context"
)

// User represents the authenticated user
type User struct {
	ID        string
	Email     string
	JlptLevel int
}

// userContextKey is the key for storing user in context
type userContextKey struct{}

// GetUserFromContext retrieves the user from the context
func GetUserFromContext(ctx context.Context) (*User, bool) {
	user, ok := ctx.Value(userContextKey{}).(*User)
	return user, ok
}
