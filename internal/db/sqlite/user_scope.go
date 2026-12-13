package sqlite

import (
	"context"

	"github.com/gabehf/koito/internal/db"
)

// userFilter returns (" AND <col> = ?", []any{uid}) when ctx carries a user ID.
func userFilter(ctx context.Context, col string) (string, []any) {
	if uid := db.UserIDFromContext(ctx); uid > 0 {
		return " AND " + col + " = ?", []any{uid}
	}
	return "", nil
}

// userWhere returns (" WHERE <col> = ?", []any{uid}) when ctx carries a user ID.
func userWhere(ctx context.Context, col string) (string, []any) {
	if uid := db.UserIDFromContext(ctx); uid > 0 {
		return " WHERE " + col + " = ?", []any{uid}
	}
	return "", nil
}
