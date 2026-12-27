package db

import (
	"context"

	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/repository"
	"gorm.io/gorm"
)

type otpRepository struct {
	db *gorm.DB
}

func NewOTPRepository(db *gorm.DB) repository.OTPRepository {
	return &otpRepository{db: db}
}

func (r *otpRepository) Create(ctx context.Context, otp *entity.OTPVerification) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Create(otp).Error)
}

func (r *otpRepository) FindByChallengeID(ctx context.Context, challengeID string) (*entity.OTPVerification, error) {
	var otp entity.OTPVerification
	err := r.db.WithContext(ctx).
		Where("challenge_id = ?", challengeID).
		First(&otp).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return &otp, nil
}

func (r *otpRepository) Update(ctx context.Context, otp *entity.OTPVerification) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Save(otp).Error)
}
