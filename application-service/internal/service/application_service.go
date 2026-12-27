package service

import (
	"context"

	"github.com/regiewby/digibank/application-service/internal/model"
)

//go:generate mockery --name=IApplicationService --output=./mock --outpkg=mock --filename=mock_application_service.go
type IApplicationService interface {
	Create(ctx context.Context, req *model.CreateApplicationRequest) (*model.CreateApplicationResponse, error)
	GetByID(ctx context.Context, applicationID string) (*model.ApplicationDetailResponse, error)
	GetCurrentByUserID(ctx context.Context, userID string) (*model.ApplicationDetailResponse, error)
	UpsertApplicant(ctx context.Context, applicationID string, req *model.UpsertApplicantRequest) (*model.StepUpdateResponse, error)
	UpsertAddresses(ctx context.Context, applicationID string, req *model.UpsertAddressesRequest) (*model.StepUpdateResponse, error)
	UpsertFinancialProfile(ctx context.Context, applicationID string, req *model.UpsertFinancialProfileRequest) (*model.StepUpdateResponse, error)
	UpsertBeneficialOwners(ctx context.Context, applicationID string, req *model.UpsertBeneficialOwnersRequest) (*model.StepUpdateResponse, error)
	CreateKYCCheck(ctx context.Context, applicationID string, req *model.CreateKYCCheckRequest) (*model.CreateKYCCheckResponse, error)
	Submit(ctx context.Context, applicationID string) (*model.SubmitApplicationResponse, error)
}
