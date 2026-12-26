package repository

import (
	"context"

	"github.com/regiewby/digibank/identity-service/internal/entity"
)

//go:generate mockery --name=OTPRepository --output=./mock --outpkg=mock --filename=mock_otp_repository.go
type OTPRepository interface {
	Create(ctx context.Context, otp *entity.OTPVerification) error
	FindByChallengeID(ctx context.Context, challengeID string) (*entity.OTPVerification, error)
	Update(ctx context.Context, otp *entity.OTPVerification) error
}
