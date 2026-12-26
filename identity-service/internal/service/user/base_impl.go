package user

import (
	"context"
	"os"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/repository"
	"github.com/regiewby/digibank/identity-service/internal/service"
)

const (
	logTag                 = "service.user"
	defaultOTPTTL          = 5 * time.Minute
	defaultOTPMaxAttempts  = 3
	defaultAccessTokenTTL  = 15 * time.Minute
	defaultSessionTTL      = 30 * 24 * time.Hour
	defaultMaxPINAttempts  = 3
	defaultPINLockDuration = 15 * time.Minute
	defaultDevTokenSecret  = "digibank-identity-dev-secret-change-in-prod"
)

var _ service.IAuthService = (*UserServiceImpl)(nil)

// OTPDeliveryFunc delivers an OTP code via SMS/email/Kafka notification-service.
type OTPDeliveryFunc func(ctx context.Context, target string, channel entity.OTPChannel, code string) error

type UserServiceImpl struct {
	UserRepository    repository.UserRepository
	OTPRepository     repository.OTPRepository
	SessionRepository repository.SessionRepository
	DeviceRepository  repository.DeviceRepository
	Validator         *validator.Validate
	TokenSecret       string
	OTPDelivery       OTPDeliveryFunc
	Now               func() time.Time
}

func NewUserService(
	userRepo repository.UserRepository,
	otpRepo repository.OTPRepository,
	sessionRepo repository.SessionRepository,
	deviceRepo repository.DeviceRepository,
	v *validator.Validate,
) *UserServiceImpl {
	secret := os.Getenv("IDENTITY_TOKEN_SECRET")
	if secret == "" {
		secret = defaultDevTokenSecret
	}
	return &UserServiceImpl{
		UserRepository:    userRepo,
		OTPRepository:     otpRepo,
		SessionRepository: sessionRepo,
		DeviceRepository:  deviceRepo,
		Validator:         v,
		TokenSecret:       secret,
		Now:               time.Now,
	}
}

func (s *UserServiceImpl) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}
