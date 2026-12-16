package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/models"
)

func (s *Sqlite) GetUserByOIDCSubject(ctx context.Context, issuer, subject string) (*models.User, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.role, u.password, u.display_name, u.bio, u.avatar_image, u.banner_image, u.banner_pos_x, u.banner_pos_y, u.banner_zoom
		FROM users u
		JOIN oidc_identities oi ON u.id = oi.user_id
		WHERE oi.issuer = ? AND oi.subject = ?
		LIMIT 1`, issuer, subject))
	if err != nil {
		return nil, fmt.Errorf("GetUserByOIDCSubject: %w", err)
	}
	return u, nil
}

func (s *Sqlite) LinkOIDCIdentity(ctx context.Context, userID int32, issuer, subject, email string) error {
	now := time.Now().Unix()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO oidc_identities (user_id, issuer, subject, email, created_at) VALUES (?, ?, ?, ?, ?)`,
		userID, issuer, subject, email, now,
	)
	if err != nil {
		return fmt.Errorf("LinkOIDCIdentity: %w", err)
	}
	return nil
}

func (s *Sqlite) GetOIDCIdentitiesByUserID(ctx context.Context, userID int32) ([]models.OIDCIdentity, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, issuer, subject, email, created_at FROM oidc_identities WHERE user_id = ? ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("GetOIDCIdentitiesByUserID: %w", err)
	}
	defer rows.Close()
	out := make([]models.OIDCIdentity, 0)
	for rows.Next() {
		var item models.OIDCIdentity
		var createdAt int64
		if err := rows.Scan(&item.ID, &item.UserID, &item.Issuer, &item.Subject, &item.Email, &createdAt); err != nil {
			return nil, fmt.Errorf("GetOIDCIdentitiesByUserID: scan: %w", err)
		}
		item.CreatedAt = time.Unix(createdAt, 0).UTC()
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetOIDCIdentitiesByUserID: rows: %w", err)
	}
	return out, nil
}

func (s *Sqlite) UnlinkOIDCIdentity(ctx context.Context, id, userID int32) error {
	res, err := s.db.ExecContext(ctx,
		`DELETE FROM oidc_identities WHERE id = ? AND user_id = ?`,
		id, userID,
	)
	if err != nil {
		return fmt.Errorf("UnlinkOIDCIdentity: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return db.ErrNotFound
	}
	return nil
}
