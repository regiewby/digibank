package repository

import (
	"context"

	"github.com/regiewby/digibank/identity-service/internal/entity"
)

//go:generate mockery --name=UserRepository --output=./mock --outpkg=mock --filename=mock_user_repository.go
type UserRepository interface {
	FindByUserID(ctx context.Context, userID string) (*entity.User, error)
	FindByPhoneNumber(ctx context.Context, phoneNumber string) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	Create(ctx context.Context, user *entity.User) error
	Update(ctx context.Context, user *entity.User) error
}
