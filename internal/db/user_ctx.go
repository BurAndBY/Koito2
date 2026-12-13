package db

import "context"

type userIDCtxKey struct{}

// WithUserID attaches the active user ID to the context for per-user query scoping.
func WithUserID(ctx context.Context, userID int32) context.Context {
	return context.WithValue(ctx, userIDCtxKey{}, userID)
}

// UserIDFromContext returns the active user ID from ctx, or 0 if unset.
func UserIDFromContext(ctx context.Context) int32 {
	if v, ok := ctx.Value(userIDCtxKey{}).(int32); ok {
		return v
	}
	return 0
}
