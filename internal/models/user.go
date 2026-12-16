package models

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	UserRoleUser  UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

type User struct {
	ID          int32      `json:"id"`
	Username    string     `json:"username"`
	DisplayName string     `json:"display_name"`
	Bio         string     `json:"bio"`
	Avatar      ImageList  `json:"avatar"`
	Banner      string     `json:"banner"`
	BannerPosX  float64    `json:"banner_pos_x"`
	BannerPosY  float64    `json:"banner_pos_y"`
	BannerZoom  float64    `json:"banner_zoom"`
	AvatarID    *uuid.UUID `json:"-"`
	BannerID    *uuid.UUID `json:"-"`
	Role        UserRole   `json:"role"` // 'admin' | 'user'
	Password    []byte     `json:"-"`
}

type ApiKey struct {
	ID        int32     `json:"id"`
	Key       string    `json:"key"`
	Label     string    `json:"label"`
	UserID    int32     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Session struct {
	ID         uuid.UUID
	UserID     int32
	CreatedAt  time.Time
	ExpiresAt  time.Time
	Persistent bool
}

type OIDCIdentity struct {
	ID        int32     `json:"id"`
	UserID    int32     `json:"user_id"`
	Issuer    string    `json:"issuer"`
	Subject   string    `json:"subject"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
