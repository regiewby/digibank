package repository

import (
	"context"
	"time"

	"github.com/regiewby/digibank/application-service/internal/entity"
)

//go:generate mockery --name=ApplicationRepository --output=./mock --outpkg=mock --filename=mock_application_repository.go
type ApplicationRepository interface {
	Create(ctx context.Context, application *entity.Application) error
	FindByApplicationID(ctx context.Context, applicationID string) (*entity.Application, error)
	FindFullByApplicationID(ctx context.Context, applicationID string) (*entity.ApplicationAggregate, error)
	FindActiveByUserID(ctx context.Context, userID string) (*entity.ApplicationAggregate, error)
	FindActiveByUserAndProduct(ctx context.Context, userID string, productCode string) (*entity.Application, error)
	UpsertApplicant(ctx context.Context, applicant *entity.Applicant) error
	ReplaceAddresses(ctx context.Context, applicationID string, addresses []*entity.Address) error
	UpsertFinancialProfile(ctx context.Context, profile *entity.FinancialProfile) error
	ReplaceBeneficialOwners(ctx context.Context, applicationID string, owners []*entity.BeneficialOwner) error
	CreateKYCCheck(ctx context.Context, check *entity.KYCCheck) error
	UpdateStatus(ctx context.Context, applicationID string, status entity.ApplicationStatus, submittedAt *time.Time) error
	FindExpiredDraftIDs(ctx context.Context, olderThan time.Time) ([]string, error)
	ExpireDraftApplications(ctx context.Context, olderThan time.Time) (int64, error)
	Delete(ctx context.Context, applicationID string) error
}
