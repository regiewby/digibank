package db

import (
	"context"

	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/repository"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repository.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindByUserID(ctx context.Context, userID string) (*entity.User, error) {
	var user entity.User
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		First(&user).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return &user, nil
}

func (r *userRepository) FindByPhoneNumber(ctx context.Context, phoneNumber string) (*entity.User, error) {
	var user entity.User
	err := r.db.WithContext(ctx).
		Where("phone_number = ? AND deleted_at IS NULL", phoneNumber).
		First(&user).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return &user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User
	err := r.db.WithContext(ctx).
		Where("email = ? AND deleted_at IS NULL", email).
		First(&user).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Create(user).Error)
}

func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Save(user).Error)
}
