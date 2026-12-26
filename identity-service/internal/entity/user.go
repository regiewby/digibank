package entity

import (
	"time"
)

type UserStatus string

const (
	UserStatusPendingVerification UserStatus = "PENDING_VERIFICATION"
	UserStatusActive              UserStatus = "ACTIVE"
	UserStatusLocked              UserStatus = "LOCKED"
	UserStatusSuspended           UserStatus = "SUSPENDED"
	UserStatusClosed              UserStatus = "CLOSED"
)

const (
	IdentifierTypePhoneNumber = "PHONENUMBER"
	IdentifierTypeEmail       = "EMAIL"
)

type User struct {
	ID                  uint64         `gorm:"column:id"`
	UserID              string         `gorm:"column:user_id"`
	IdentifierType      IdentifierType `gorm:"column:identifier_type"`
	PhoneNumber         *string        `gorm:"column:phone_number"`
	PhoneVerifiedAt     *time.Time     `gorm:"column:phone_verified_at"`
	Email               *string        `gorm:"column:email"`
	EmailVerifiedAt     *time.Time     `gorm:"column:email_verified_at"`
	PasswordHash        *string        `gorm:"column:password_hash"`
	PinHash             *string        `gorm:"column:pin_hash"`
	Status              UserStatus     `gorm:"column:status"`
	FailedLoginAttempts uint32         `gorm:"column:failed_login_attempts"`
	FailedPinAttempts   uint32         `gorm:"column:failed_pin_attempts"`
	LockedUntil         *time.Time     `gorm:"column:locked_until"`
	MFAEnabled          bool           `gorm:"column:mfa_enabled"`
	PasswordChangedAt   *time.Time     `gorm:"column:password_changed_at"`
	PinChangedAt        *time.Time     `gorm:"column:pin_changed_at"`
	LastLoginAt         *time.Time     `gorm:"column:last_login_at"`
	LastLoginIP         *string        `gorm:"column:last_login_ip"`
	CreatedAt           time.Time      `gorm:"column:created_at"`
	UpdatedAt           time.Time      `gorm:"column:updated_at"`
	DeletedAt           *time.Time     `gorm:"column:deleted_at"`
}

type Identifu struct {
}

func (u *User) TableName() string {
	return "users"
}
