package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	ErrLfmTokenNotFound     = errors.New("lastfm token not found or expired")
	ErrLfmTokenUnauthorized = errors.New("lastfm token has not been authorized")
)

func (s *Sqlite) CreateLfmToken(ctx context.Context, token string, expiresAt time.Time) error {
	now := time.Now().Unix()
	_, _ = s.db.ExecContext(ctx, `DELETE FROM lfm_auth_tokens WHERE expires_at <= ?`, now)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO lfm_auth_tokens (token, created_at, expires_at) VALUES (?, ?, ?)`,
		token, now, expiresAt.Unix(),
	)
	if err != nil {
		return fmt.Errorf("CreateLfmToken: %w", err)
	}
	return nil
}

func (s *Sqlite) AuthorizeLfmToken(ctx context.Context, token string, userID int32) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE lfm_auth_tokens SET user_id = ? WHERE token = ? AND expires_at > ?`,
		userID, token, time.Now().Unix(),
	)
	if err != nil {
		return fmt.Errorf("AuthorizeLfmToken: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrLfmTokenNotFound
	}
	return nil
}

func (s *Sqlite) ConsumeLfmToken(ctx context.Context, token string) (int32, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("ConsumeLfmToken: BeginTx: %w", err)
	}
	defer tx.Rollback()

	var userID sql.NullInt32
	var expiresAt int64
	err = tx.QueryRowContext(ctx,
		`SELECT user_id, expires_at FROM lfm_auth_tokens WHERE token = ?`,
		token,
	).Scan(&userID, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrLfmTokenNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("ConsumeLfmToken: %w", err)
	}
	if expiresAt <= time.Now().Unix() {
		_, _ = tx.ExecContext(ctx, `DELETE FROM lfm_auth_tokens WHERE token = ?`, token)
		_ = tx.Commit()
		return 0, ErrLfmTokenNotFound
	}
	if !userID.Valid || userID.Int32 == 0 {
		return 0, ErrLfmTokenUnauthorized
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM lfm_auth_tokens WHERE token = ?`, token); err != nil {
		return 0, fmt.Errorf("ConsumeLfmToken: delete: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("ConsumeLfmToken: commit: %w", err)
	}
	return userID.Int32, nil
}

func (s *Sqlite) DeleteExpiredLfmTokens(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM lfm_auth_tokens WHERE expires_at <= ?`, time.Now().Unix())
	return err
}
