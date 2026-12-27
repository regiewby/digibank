package entity

import "time"

type DeviceType string

const (
	DeviceTypeIOS     DeviceType = "IOS"
	DeviceTypeAndroid DeviceType = "ANDROID"
	DeviceTypeWeb     DeviceType = "WEB"
)

func (d DeviceType) IsValid() bool {
	switch d {
	case DeviceTypeIOS, DeviceTypeAndroid, DeviceTypeWeb:
		return true
	default:
		return false
	}
}

type UserDevice struct {
	ID         uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	DeviceID   string     `gorm:"column:device_id"`
	UserID     string     `gorm:"column:user_id"`
	DeviceName *string    `gorm:"column:device_name"`
	DeviceType DeviceType `gorm:"column:device_type"`
	OSVersion  *string    `gorm:"column:os_version"`
	AppVersion *string    `gorm:"column:app_version"`
	PushToken  *string    `gorm:"column:push_token"`
	IsTrusted  bool       `gorm:"column:is_trusted"`
	TrustedAt  *time.Time `gorm:"column:trusted_at"`
	LastSeenAt *time.Time `gorm:"column:last_seen_at"`
	RevokedAt  *time.Time `gorm:"column:revoked_at"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at"`
	DeletedAt  *time.Time `gorm:"column:deleted_at"`
}

func (d *UserDevice) TableName() string {
	return "user_devices"
}
