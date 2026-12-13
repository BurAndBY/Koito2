package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gabehf/koito/internal/catalog"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/models"
)

const defaultObsessionDuration = 7 * 24 * time.Hour

type obsessionRow struct {
	id        int32
	userID    int32
	trackID   int32
	title     string
	reason    string
	createdAt int64
	expiresAt int64
}

func (s *Sqlite) hydrateObsession(ctx context.Context, r obsessionRow, nowUnix int64) (*models.Obsession, error) {
	artists, err := s.artistsForTrack(ctx, r.trackID)
	if err != nil {
		return nil, err
	}
	imgid, err := s.imageForTrack(ctx, r.trackID)
	if err != nil {
		return nil, err
	}
	return &models.Obsession{
		ID:     r.id,
		UserID: r.userID,
		Track: models.SimpleTrack{
			ID:      r.trackID,
			Title:   r.title,
			Artists: artists,
			Image:   catalog.BuildImageList(imgid),
		},
		Reason:    r.reason,
		CreatedAt: time.Unix(r.createdAt, 0).UTC(),
		ExpiresAt: time.Unix(r.expiresAt, 0).UTC(),
		IsActive:  r.expiresAt > nowUnix,
	}, nil
}

func (s *Sqlite) GetCurrentObsession(ctx context.Context) (*models.Obsession, error) {
	now := time.Now().Unix()
	uf, uargs := userFilter(ctx, "o.user_id")
	args := append([]any{now}, uargs...)

	var r obsessionRow
	err := s.db.QueryRowContext(ctx, `
		SELECT o.id, o.user_id, o.track_id, twt.title, o.reason, o.created_at, o.expires_at
		FROM obsessions o
		JOIN tracks_with_title twt ON o.track_id = twt.id
		WHERE o.expires_at > ?`+uf+`
		ORDER BY o.created_at DESC
		LIMIT 1`, args...).Scan(
		&r.id, &r.userID, &r.trackID, &r.title, &r.reason, &r.createdAt, &r.expiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("GetCurrentObsession: %w", err)
	}
	return s.hydrateObsession(ctx, r, now)
}

func (s *Sqlite) GetObsessions(ctx context.Context, limit, offset int) ([]*models.Obsession, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	if offset < 0 {
		offset = 0
	}
	uw, uargs := userWhere(ctx, "user_id")
	var total int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM obsessions`+uw, uargs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("GetObsessions: count: %w", err)
	}

	uwO, uargsO := userWhere(ctx, "o.user_id")
	args := append(append([]any{}, uargsO...), limit, offset)
	rows, err := s.db.QueryContext(ctx, `
		SELECT o.id, o.user_id, o.track_id, twt.title, o.reason, o.created_at, o.expires_at
		FROM obsessions o
		JOIN tracks_with_title twt ON o.track_id = twt.id`+uwO+`
		ORDER BY o.created_at DESC
		LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("GetObsessions: query: %w", err)
	}

	var raw []obsessionRow
	for rows.Next() {
		var r obsessionRow
		if err := rows.Scan(&r.id, &r.userID, &r.trackID, &r.title, &r.reason, &r.createdAt, &r.expiresAt); err != nil {
			rows.Close()
			return nil, 0, err
		}
		raw = append(raw, r)
	}
	if err := rows.Close(); err != nil {
		return nil, 0, err
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	now := time.Now().Unix()
	result := make([]*models.Obsession, 0, len(raw))
	for _, r := range raw {
		obs, err := s.hydrateObsession(ctx, r, now)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, obs)
	}
	return result, total, nil
}

func (s *Sqlite) SetObsession(ctx context.Context, opts db.SetObsessionOpts) (*models.Obsession, error) {
	if opts.UserID == 0 {
		opts.UserID = db.UserIDFromContext(ctx)
	}
	if opts.UserID == 0 || opts.TrackID == 0 {
		return nil, errors.New("SetObsession: user_id and track_id are required")
	}

	reason := strings.TrimSpace(opts.Reason)
	if utf8.RuneCountInString(reason) > 200 {
		return nil, errors.New("SetObsession: reason must be at most 200 characters")
	}

	now := time.Now().UTC()
	createdAt := opts.CreatedAt
	if createdAt.IsZero() {
		createdAt = now
	}
	expiresAt := opts.ExpiresAt
	if expiresAt.IsZero() {
		expiresAt = createdAt.Add(defaultObsessionDuration)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("SetObsession: BeginTx: %w", err)
	}
	defer tx.Rollback()

	// If this obsession is active now, expire any previously active obsession for this user.
	if expiresAt.After(now) {
		if _, err := tx.ExecContext(ctx,
			`UPDATE obsessions SET expires_at = ? WHERE user_id = ? AND expires_at > ?`,
			now.Unix(), opts.UserID, now.Unix()); err != nil {
			return nil, fmt.Errorf("SetObsession: expire previous: %w", err)
		}
	}

	res, err := tx.ExecContext(ctx,
		`INSERT INTO obsessions (user_id, track_id, reason, created_at, expires_at) VALUES (?,?,?,?,?)`,
		opts.UserID, opts.TrackID, reason, createdAt.Unix(), expiresAt.Unix(),
	)
	if err != nil {
		return nil, fmt.Errorf("SetObsession: insert: %w", err)
	}
	id64, _ := res.LastInsertId()

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("SetObsession: commit: %w", err)
	}

	var title string
	_ = s.db.QueryRowContext(ctx, `SELECT title FROM tracks_with_title WHERE id = ?`, opts.TrackID).Scan(&title)

	return s.hydrateObsession(ctx, obsessionRow{
		id:        int32(id64),
		userID:    opts.UserID,
		trackID:   opts.TrackID,
		title:     title,
		reason:    reason,
		createdAt: createdAt.Unix(),
		expiresAt: expiresAt.Unix(),
	}, now.Unix())
}

func (s *Sqlite) ClearCurrentObsession(ctx context.Context) error {
	uid := db.UserIDFromContext(ctx)
	if uid == 0 {
		return errors.New("ClearCurrentObsession: user_id is required")
	}
	now := time.Now().Unix()
	_, err := s.db.ExecContext(ctx,
		`UPDATE obsessions SET expires_at = ? WHERE user_id = ? AND expires_at > ?`,
		now, uid, now)
	return err
}

func (s *Sqlite) DeleteObsession(ctx context.Context, id int32) error {
	if id == 0 {
		return errors.New("DeleteObsession: id is required")
	}
	uf, uargs := userFilter(ctx, "user_id")
	args := append([]any{id}, uargs...)
	_, err := s.db.ExecContext(ctx, `DELETE FROM obsessions WHERE id = ?`+uf, args...)
	return err
}
