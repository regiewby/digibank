package db

import (
	"context"

	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/repository"
	"gorm.io/gorm"
)

type deviceRepository struct {
	db *gorm.DB
}

func NewDeviceRepository(db *gorm.DB) repository.DeviceRepository {
	return &deviceRepository{db: db}
}

func (r *deviceRepository) FindByUserAndDeviceID(ctx context.Context, userID, deviceID string) (*entity.UserDevice, error) {
	var device entity.UserDevice
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND device_id = ? AND deleted_at IS NULL", userID, deviceID).
		First(&device).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return &device, nil
}

func (r *deviceRepository) Create(ctx context.Context, device *entity.UserDevice) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Create(device).Error)
}

func (r *deviceRepository) Update(ctx context.Context, device *entity.UserDevice) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Save(device).Error)
}
