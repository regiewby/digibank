package service

import (
	"context"

	"github.com/regiewby/digibank/identity-service/internal/model"
)

//go:generate mockery --name=IAuthService --output=./mock --outpkg=mock --filename=mock_auth_service.go
type IAuthService interface {
	Create(ctx context.Context, req *model.SignupRequest) (*model.GenericResponse, error)
	RequestOTP(ctx context.Context, req *model.RequestOTPRequest) (*model.RequestOTPResponse, error)
	VerifyOTP(ctx context.Context, req *model.VerifyOTPRequest) (*model.AuthSessionResponse, error)
	CreatePIN(ctx context.Context, req *model.CreatePINRequest) (*model.GenericResponse, error)
	LoginMFA(ctx context.Context, req *model.LoginMFARequest) (*model.AuthSessionResponse, error)
	BindDevice(ctx context.Context, req *model.BindDeviceRequest) (*model.BindDeviceResponse, error)
}
