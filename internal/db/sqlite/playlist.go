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
	"github.com/google/uuid"
)

const (
	maxPlaylistTitleLen = 120
	maxPlaylistDescLen  = 500
)

var ErrPlaylistForbidden = errors.New("playlist belongs to another user")

func validatePlaylistTitle(title string) (string, error) {
	t := strings.TrimSpace(title)
	n := utf8.RuneCountInString(t)
	if n < 1 || n > maxPlaylistTitleLen {
		return "", fmt.Errorf("playlist title must be between 1 and %d characters", maxPlaylistTitleLen)
	}
	return t, nil
}

func validatePlaylistDesc(desc string) (string, error) {
	d := strings.TrimSpace(desc)
	if utf8.RuneCountInString(d) > maxPlaylistDescLen {
		return "", fmt.Errorf("playlist description must be at most %d characters", maxPlaylistDescLen)
	}
	return d, nil
}

func (s *Sqlite) GetPlaylists(ctx context.Context, includePrivate bool) ([]*models.Playlist, error) {
	uw, uargs := userWhere(ctx, "p.user_id")
	visFilter := ""
	if !includePrivate {
		if uw == "" {
			visFilter = " WHERE p.is_public = 1"
		} else {
			visFilter = " AND p.is_public = 1"
		}
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT p.id, p.user_id, u.username, p.title, p.description, p.image, p.is_public,
		       p.created_at, p.updated_at,
		       COUNT(pt.id) AS track_count,
		       COALESCE(SUM(t.duration), 0) AS total_duration,
		       (
		           SELECT r.image FROM playlist_tracks pt2
		           JOIN tracks t2 ON pt2.track_id = t2.id
		           JOIN releases r ON t2.release_id = r.id
		           WHERE pt2.playlist_id = p.id AND r.image IS NOT NULL
		           ORDER BY pt2.position ASC, pt2.id ASC
		           LIMIT 1
		       ) AS fallback_image
		FROM playlists p
		JOIN users u ON p.user_id = u.id
		LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id
		LEFT JOIN tracks t ON pt.track_id = t.id`+uw+visFilter+`
		GROUP BY p.id
		ORDER BY p.updated_at DESC, p.id DESC`, uargs...)
	if err != nil {
		return nil, fmt.Errorf("GetPlaylists: %w", err)
	}
	defer rows.Close()

	playlists := make([]*models.Playlist, 0)
	for rows.Next() {
		var p models.Playlist
		var imgStr, fallbackImg sql.NullString
		var isPub int
		var createdAt, updatedAt int64
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.Username, &p.Title, &p.Description, &imgStr, &isPub,
			&createdAt, &updatedAt, &p.TrackCount, &p.TotalDuration, &fallbackImg,
		); err != nil {
			return nil, fmt.Errorf("GetPlaylists: scan: %w", err)
		}
		p.IsPublic = isPub == 1
		p.CreatedAt = time.Unix(createdAt, 0).UTC()
		p.UpdatedAt = time.Unix(updatedAt, 0).UTC()
		p.ImageID = parseNullableUUID(imgStr)
		if p.ImageID != nil {
			p.Image = catalog.BuildImageList(p.ImageID)
		} else if fb := parseNullableUUID(fallbackImg); fb != nil {
			p.Image = catalog.BuildImageList(fb)
		}
		playlists = append(playlists, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetPlaylists: %w", err)
	}
	return playlists, nil
}

type playlistTrackScan struct {
	id         int32
	position   int32
	addedAt    int64
	trackID    int32
	trackTitle string
	albumID    int32
	albumTitle string
	duration   int32
	albumImg   sql.NullString
}

func (s *Sqlite) GetPlaylist(ctx context.Context, id int32) (*models.Playlist, error) {
	var p models.Playlist
	var imgStr sql.NullString
	var isPub int
	var createdAt, updatedAt int64

	err := s.db.QueryRowContext(ctx, `
		SELECT p.id, p.user_id, u.username, p.title, p.description, p.image, p.is_public,
		       p.created_at, p.updated_at
		FROM playlists p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?`, id).Scan(
		&p.ID, &p.UserID, &p.Username, &p.Title, &p.Description, &imgStr, &isPub,
		&createdAt, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, db.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("GetPlaylist: %w", err)
	}
	p.IsPublic = isPub == 1
	p.CreatedAt = time.Unix(createdAt, 0).UTC()
	p.UpdatedAt = time.Unix(updatedAt, 0).UTC()
	p.ImageID = parseNullableUUID(imgStr)

	rows, err := s.db.QueryContext(ctx, `
		SELECT pt.id, pt.position, pt.added_at, pt.track_id, twt.title,
		       t.release_id, rwt.title, t.duration, r.image
		FROM playlist_tracks pt
		JOIN tracks t ON pt.track_id = t.id
		JOIN tracks_with_title twt ON t.id = twt.id
		JOIN releases r ON t.release_id = r.id
		JOIN releases_with_title rwt ON r.id = rwt.id
		WHERE pt.playlist_id = ?
		ORDER BY pt.position ASC, pt.id ASC`, id)
	if err != nil {
		return nil, fmt.Errorf("GetPlaylist: tracks: %w", err)
	}

	var scanned []playlistTrackScan
	for rows.Next() {
		var r playlistTrackScan
		if err := rows.Scan(
			&r.id, &r.position, &r.addedAt, &r.trackID, &r.trackTitle,
			&r.albumID, &r.albumTitle, &r.duration, &r.albumImg,
		); err != nil {
			rows.Close()
			return nil, fmt.Errorf("GetPlaylist: scan track: %w", err)
		}
		scanned = append(scanned, r)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tracks := make([]models.PlaylistTrack, 0, len(scanned))
	var totalDur int64
	var fallbackImg *uuid.UUID
	for _, r := range scanned {
		artists, err := s.artistsForTrack(ctx, r.trackID)
		if err != nil {
			return nil, fmt.Errorf("GetPlaylist: artists: %w", err)
		}
		imgID := parseNullableUUID(r.albumImg)
		if fallbackImg == nil && imgID != nil {
			fallbackImg = imgID
		}
		totalDur += int64(r.duration)
		tracks = append(tracks, models.PlaylistTrack{
			ID:       r.id,
			Position: r.position,
			AddedAt:  time.Unix(r.addedAt, 0).UTC(),
			AlbumID:  r.albumID,
			AlbumTitle: r.albumTitle,
			Duration: r.duration,
			Track: models.SimpleTrack{
				ID:      r.trackID,
				Title:   r.trackTitle,
				Artists: artists,
				Image:   catalog.BuildImageList(imgID),
			},
		})
	}

	p.Tracks = tracks
	p.TrackCount = int64(len(tracks))
	p.TotalDuration = totalDur
	if p.ImageID != nil {
		p.Image = catalog.BuildImageList(p.ImageID)
	} else if fallbackImg != nil {
		p.Image = catalog.BuildImageList(fallbackImg)
	}

	return &p, nil
}

func (s *Sqlite) CreatePlaylist(ctx context.Context, opts db.CreatePlaylistOpts) (*models.Playlist, error) {
	if opts.UserID == 0 {
		return nil, errors.New("CreatePlaylist: user_id is required")
	}
	title, err := validatePlaylistTitle(opts.Title)
	if err != nil {
		return nil, err
	}
	desc, err := validatePlaylistDesc(opts.Description)
	if err != nil {
		return nil, err
	}

	now := time.Now().Unix()
	isPub := 0
	if opts.IsPublic {
		isPub = 1
	}

	res, err := s.db.ExecContext(ctx, `
		INSERT INTO playlists (user_id, title, description, is_public, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		opts.UserID, title, desc, isPub, now, now)
	if err != nil {
		return nil, fmt.Errorf("CreatePlaylist: %w", err)
	}
	id64, _ := res.LastInsertId()
	return s.GetPlaylist(ctx, int32(id64))
}

func (s *Sqlite) checkPlaylistOwner(ctx context.Context, playlistID, userID int32) error {
	var ownerID int32
	err := s.db.QueryRowContext(ctx, `SELECT user_id FROM playlists WHERE id = ?`, playlistID).Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.ErrNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != userID {
		return ErrPlaylistForbidden
	}
	return nil
}

func (s *Sqlite) UpdatePlaylist(ctx context.Context, opts db.UpdatePlaylistOpts) error {
	if opts.ID == 0 || opts.UserID == 0 {
		return errors.New("UpdatePlaylist: id and user_id are required")
	}
	if err := s.checkPlaylistOwner(ctx, opts.ID, opts.UserID); err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("UpdatePlaylist: BeginTx: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().Unix()
	if opts.Title != nil {
		t, err := validatePlaylistTitle(*opts.Title)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE playlists SET title = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			t, now, opts.ID, opts.UserID); err != nil {
			return err
		}
	}
	if opts.Description != nil {
		d, err := validatePlaylistDesc(*opts.Description)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE playlists SET description = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			d, now, opts.ID, opts.UserID); err != nil {
			return err
		}
	}
	if opts.IsPublic != nil {
		isPub := 0
		if *opts.IsPublic {
			isPub = 1
		}
		if _, err := tx.ExecContext(ctx, `UPDATE playlists SET is_public = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			isPub, now, opts.ID, opts.UserID); err != nil {
			return err
		}
	}
	if opts.ClearImage {
		if _, err := tx.ExecContext(ctx, `UPDATE playlists SET image = NULL, image_source = NULL, updated_at = ? WHERE id = ? AND user_id = ?`,
			now, opts.ID, opts.UserID); err != nil {
			return err
		}
	} else if opts.Image != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE playlists SET image = ?, image_source = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			opts.Image.String(), opts.ImageSrc, now, opts.ID, opts.UserID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Sqlite) DeletePlaylist(ctx context.Context, id int32, userID int32) error {
	if err := s.checkPlaylistOwner(ctx, id, userID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM playlists WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

func (s *Sqlite) AddTrackToPlaylist(ctx context.Context, playlistID, trackID, userID int32) (*models.PlaylistTrack, error) {
	if playlistID == 0 || trackID == 0 || userID == 0 {
		return nil, errors.New("AddTrackToPlaylist: playlist_id, track_id, and user_id are required")
	}
	if err := s.checkPlaylistOwner(ctx, playlistID, userID); err != nil {
		return nil, err
	}

	var trackTitle string
	var albumID, duration int32
	var albumTitle string
	var albumImg sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT twt.title, t.release_id, rwt.title, t.duration, r.image
		FROM tracks t
		JOIN tracks_with_title twt ON t.id = twt.id
		JOIN releases r ON t.release_id = r.id
		JOIN releases_with_title rwt ON r.id = rwt.id
		WHERE t.id = ?`, trackID).Scan(&trackTitle, &albumID, &albumTitle, &duration, &albumImg)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("AddTrackToPlaylist: track %w", db.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("AddTrackToPlaylist: track lookup: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("AddTrackToPlaylist: BeginTx: %w", err)
	}
	defer tx.Rollback()

	var nextPos int32
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) + 1 FROM playlist_tracks WHERE playlist_id = ?`,
		playlistID).Scan(&nextPos); err != nil {
		return nil, err
	}

	now := time.Now().Unix()
	res, err := tx.ExecContext(ctx, `
		INSERT INTO playlist_tracks (playlist_id, track_id, position, added_at)
		VALUES (?, ?, ?, ?)`, playlistID, trackID, nextPos, now)
	if err != nil {
		return nil, fmt.Errorf("AddTrackToPlaylist: insert: %w", err)
	}
	itemID, _ := res.LastInsertId()

	if _, err := tx.ExecContext(ctx, `UPDATE playlists SET updated_at = ? WHERE id = ?`, now, playlistID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	artists, err := s.artistsForTrack(ctx, trackID)
	if err != nil {
		return nil, err
	}
	return &models.PlaylistTrack{
		ID:         int32(itemID),
		Position:   nextPos,
		AddedAt:    time.Unix(now, 0).UTC(),
		AlbumID:    albumID,
		AlbumTitle: albumTitle,
		Duration:   duration,
		Track: models.SimpleTrack{
			ID:      trackID,
			Title:   trackTitle,
			Artists: artists,
			Image:   catalog.BuildImageList(parseNullableUUID(albumImg)),
		},
	}, nil
}

func (s *Sqlite) RemoveTrackFromPlaylist(ctx context.Context, playlistID, itemID, userID int32) error {
	if err := s.checkPlaylistOwner(ctx, playlistID, userID); err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("RemoveTrackFromPlaylist: BeginTx: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `DELETE FROM playlist_tracks WHERE id = ? AND playlist_id = ?`, itemID, playlistID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return db.ErrNotFound
	}

	rows, err := tx.QueryContext(ctx, `SELECT id FROM playlist_tracks WHERE playlist_id = ? ORDER BY position ASC, id ASC`, playlistID)
	if err != nil {
		return err
	}
	var remaining []int32
	for rows.Next() {
		var rid int32
		if err := rows.Scan(&rid); err != nil {
			rows.Close()
			return err
		}
		remaining = append(remaining, rid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for idx, rid := range remaining {
		if _, err := tx.ExecContext(ctx, `UPDATE playlist_tracks SET position = ? WHERE id = ?`, idx, rid); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE playlists SET updated_at = ? WHERE id = ?`, time.Now().Unix(), playlistID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Sqlite) ReorderPlaylistTracks(ctx context.Context, playlistID int32, itemIDs []int32, userID int32) error {
	if err := s.checkPlaylistOwner(ctx, playlistID, userID); err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("ReorderPlaylistTracks: BeginTx: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `SELECT id FROM playlist_tracks WHERE playlist_id = ? ORDER BY position ASC, id ASC`, playlistID)
	if err != nil {
		return err
	}
	existing := make(map[int32]bool)
	var orderedExisting []int32
	for rows.Next() {
		var id int32
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		existing[id] = true
		orderedExisting = append(orderedExisting, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	pos := 0
	seen := make(map[int32]bool, len(itemIDs))
	for _, id := range itemIDs {
		if !existing[id] || seen[id] {
			continue
		}
		seen[id] = true
		if _, err := tx.ExecContext(ctx, `UPDATE playlist_tracks SET position = ? WHERE id = ? AND playlist_id = ?`, pos, id, playlistID); err != nil {
			return err
		}
		pos++
	}
	for _, id := range orderedExisting {
		if !seen[id] {
			if _, err := tx.ExecContext(ctx, `UPDATE playlist_tracks SET position = ? WHERE id = ? AND playlist_id = ?`, pos, id, playlistID); err != nil {
				return err
			}
			pos++
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE playlists SET updated_at = ? WHERE id = ?`, time.Now().Unix(), playlistID); err != nil {
		return err
	}
	return tx.Commit()
}
