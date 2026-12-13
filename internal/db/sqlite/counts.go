package sqlite

import (
	"context"
	"errors"
	"fmt"

	"github.com/gabehf/koito/internal/db"
)

func (s *Sqlite) CountListens(ctx context.Context, timeframe db.Timeframe) (int64, error) {
	t1, t2 := db.TimeframeToTimeRange(timeframe)
	uf, uargs := userFilter(ctx, "user_id")
	args := append([]any{t1.Unix(), t2.Unix()}, uargs...)
	var count int64
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM listens WHERE listened_at BETWEEN ? AND ?`+uf,
		args...).Scan(&count)
	return count, err
}

func (s *Sqlite) CountListensToItem(ctx context.Context, opts db.TimeListenedOpts) (int64, error) {
	t1, t2 := db.TimeframeToTimeRange(opts.Timeframe)
	ufL, uargs := userFilter(ctx, "l.user_id")
	uf, _ := userFilter(ctx, "user_id")
	var count int64
	var err error
	switch {
	case opts.ArtistID > 0:
		args := append([]any{t1.Unix(), t2.Unix(), opts.ArtistID}, uargs...)
		err = s.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM listens l
			JOIN artist_tracks at2 ON l.track_id = at2.track_id
			WHERE l.listened_at BETWEEN ? AND ? AND at2.artist_id = ?`+ufL,
			args...).Scan(&count)
	case opts.AlbumID > 0:
		args := append([]any{t1.Unix(), t2.Unix(), opts.AlbumID}, uargs...)
		err = s.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM listens l
			JOIN tracks t ON l.track_id = t.id
			WHERE l.listened_at BETWEEN ? AND ? AND t.release_id = ?`+ufL,
			args...).Scan(&count)
	case opts.TrackID > 0:
		args := append([]any{t1.Unix(), t2.Unix(), opts.TrackID}, uargs...)
		err = s.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM listens
			WHERE listened_at BETWEEN ? AND ? AND track_id = ?`+uf,
			args...).Scan(&count)
	default:
		return 0, errors.New("CountListensToItem: an id must be provided")
	}
	if err != nil {
		return 0, fmt.Errorf("CountListensToItem: %w", err)
	}
	return count, nil
}

func (s *Sqlite) CountTimeListened(ctx context.Context, timeframe db.Timeframe) (int64, error) {
	t1, t2 := db.TimeframeToTimeRange(timeframe)
	ufL, uargs := userFilter(ctx, "l.user_id")
	args := append([]any{t1.Unix(), t2.Unix()}, uargs...)
	var seconds int64
	err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(t.duration), 0)
		FROM listens l JOIN tracks t ON l.track_id = t.id
		WHERE l.listened_at BETWEEN ? AND ?`+ufL,
		args...).Scan(&seconds)
	return seconds, err
}

func (s *Sqlite) CountTimeListenedToItem(ctx context.Context, opts db.TimeListenedOpts) (int64, error) {
	t1, t2 := db.TimeframeToTimeRange(opts.Timeframe)
	ufL, uargs := userFilter(ctx, "l.user_id")
	var seconds int64
	var err error
	switch {
	case opts.ArtistID > 0:
		args := append([]any{t1.Unix(), t2.Unix(), opts.ArtistID}, uargs...)
		err = s.db.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(t.duration), 0)
			FROM listens l JOIN tracks t ON l.track_id = t.id
			JOIN artist_tracks at2 ON t.id = at2.track_id
			WHERE l.listened_at BETWEEN ? AND ? AND at2.artist_id = ?`+ufL,
			args...).Scan(&seconds)
	case opts.AlbumID > 0:
		args := append([]any{t1.Unix(), t2.Unix(), opts.AlbumID}, uargs...)
		err = s.db.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(t.duration), 0)
			FROM listens l JOIN tracks t ON l.track_id = t.id
			WHERE l.listened_at BETWEEN ? AND ? AND t.release_id = ?`+ufL,
			args...).Scan(&seconds)
	case opts.TrackID > 0:
		args := append([]any{t1.Unix(), t2.Unix(), opts.TrackID}, uargs...)
		err = s.db.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(t.duration), 0)
			FROM listens l JOIN tracks t ON l.track_id = t.id
			WHERE l.listened_at BETWEEN ? AND ? AND t.id = ?`+ufL,
			args...).Scan(&seconds)
	default:
		return 0, errors.New("CountTimeListenedToItem: an id must be provided")
	}
	if err != nil {
		return 0, fmt.Errorf("CountTimeListenedToItem: %w", err)
	}
	return seconds, nil
}
