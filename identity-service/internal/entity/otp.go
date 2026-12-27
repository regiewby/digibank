package entity

import "time"

type OTPChannel string

const (
	OTPChannelSMS   OTPChannel = "SMS"
	OTPChannelEmail OTPChannel = "EMAIL"
)

type OTPPurpose string

const (
	OTPPurposeSignup OTPPurpose = "SIGNUP"
	OTPPurposeLogin  OTPPurpose = "LOGIN"
)

func (p OTPPurpose) IsValid() bool {
	switch p {
	case OTPPurposeSignup, OTPPurposeLogin:
		return true
	default:
		return false
	}
}

type OTPStatus string

const (
	OTPStatusPending  OTPStatus = "PENDING"
	OTPStatusVerified OTPStatus = "VERIFIED"
	OTPStatusExpired  OTPStatus = "EXPIRED"
	OTPStatusLocked   OTPStatus = "LOCKED"
)

type OTPVerification struct {
	ID          uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	ChallengeID string     `gorm:"column:challenge_id"`
	UserID      string     `gorm:"column:user_id"`
	Target      string     `gorm:"column:target"`
	Channel     OTPChannel `gorm:"column:channel"`
	Purpose     OTPPurpose `gorm:"column:purpose"`
	CodeHash    string     `gorm:"column:code_hash"`
	Attempts    uint32     `gorm:"column:attempts"`
	MaxAttempts uint32     `gorm:"column:max_attempts"`
	Status      OTPStatus  `gorm:"column:status"`
	ExpiresAt   time.Time  `gorm:"column:expires_at"`
	VerifiedAt  *time.Time `gorm:"column:verified_at"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}

func (o *OTPVerification) TableName() string {
	return "otp_verifications"
}
