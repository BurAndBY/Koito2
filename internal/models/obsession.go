package models

import "time"

type Obsession struct {
	ID        int32       `json:"id"`
	UserID    int32       `json:"user_id"`
	Track     SimpleTrack `json:"track"`
	Reason    string      `json:"reason"`
	CreatedAt time.Time   `json:"created_at"`
	ExpiresAt time.Time   `json:"expires_at"`
	IsActive  bool        `json:"is_active"`
}
