package entity

import "time"

type SessionStatus string

const (
	SessionStatusActive  SessionStatus = "ACTIVE"
	SessionStatusRevoked SessionStatus = "REVOKED"
	SessionStatusExpired SessionStatus = "EXPIRED"
)

type Session struct {
	ID               uint64        `gorm:"column:id;primaryKey;autoIncrement"`
	SessionID        string        `gorm:"column:session_id"`
	UserID           string        `gorm:"column:user_id"`
	RefreshTokenHash string        `gorm:"column:refresh_token_hash"`
	Status           SessionStatus `gorm:"column:status"`
	LastActiveAt     *time.Time    `gorm:"column:last_active_at"`
	ExpiresAt        time.Time     `gorm:"column:expires_at"`
	RevokedAt        *time.Time    `gorm:"column:revoked_at"`
	CreatedAt        time.Time     `gorm:"column:created_at"`
	UpdatedAt        time.Time     `gorm:"column:updated_at"`
}

func (s *Session) TableName() string {
	return "sessions"
}
