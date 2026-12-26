package service

import (
	"context"

	"github.com/regiewby/digibank/identity-service/internal/model"
)

//go:generate mockery --name=IAuthService --output=./mock --outpkg=mock --filename=mock_auth_service.go
type IAuthService interface {
	Create(ctx context.Context, req *model.SignupRequest) (*model.GenericResponse, error)
}
