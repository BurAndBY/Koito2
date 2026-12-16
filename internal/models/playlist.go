package models

import (
	"time"

	"github.com/google/uuid"
)

type PlaylistTrack struct {
	ID         int32       `json:"id"`
	Position   int32       `json:"position"`
	AddedAt    time.Time   `json:"added_at"`
	Track      SimpleTrack `json:"track"`
	AlbumID    int32       `json:"album_id"`
	AlbumTitle string      `json:"album_title"`
	Duration   int32       `json:"duration"`
}

type Playlist struct {
	ID            int32           `json:"id"`
	UserID        int32           `json:"user_id"`
	Username      string          `json:"username"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	Image         ImageList       `json:"image"`
	ImageID       *uuid.UUID      `json:"-"`
	IsPublic      bool            `json:"is_public"`
	TrackCount    int64           `json:"track_count"`
	TotalDuration int64           `json:"total_duration"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	Tracks        []PlaylistTrack `json:"tracks,omitempty"`
}
