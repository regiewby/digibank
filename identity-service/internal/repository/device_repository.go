package repository

import (
	"context"

	"github.com/regiewby/digibank/identity-service/internal/entity"
)

//go:generate mockery --name=DeviceRepository --output=./mock --outpkg=mock --filename=mock_device_repository.go
type DeviceRepository interface {
	FindByUserAndDeviceID(ctx context.Context, userID, deviceID string) (*entity.UserDevice, error)
	Create(ctx context.Context, device *entity.UserDevice) error
	Update(ctx context.Context, device *entity.UserDevice) error
}
