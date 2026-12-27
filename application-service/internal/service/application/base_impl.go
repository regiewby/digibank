package application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/repository"
	"github.com/regiewby/digibank/application-service/internal/temporal"
	"github.com/regiewby/digibank/application-service/internal/temporal/workflow"
	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/common/slog"
)

const (
	logTag     = "service.application"
	dateLayout = "2006-01-02"

	NextStepApplicant        = "APPLICANT"
	NextStepAddresses        = "ADDRESSES"
	NextStepFinancialProfile = "FINANCIAL_PROFILE"
	NextStepBeneficialOwners = "BENEFICIAL_OWNERS"
	NextStepKYCChecks        = "KYC_CHECKS"
	NextStepSubmit           = "SUBMIT"
	NextStepNone             = "NONE"
)

type ApplicationServiceImpl struct {
	ApplicationRepository repository.ApplicationRepository
	WorkflowClient        temporal.WorkflowClient
	Validator             *validator.Validate
	DraftTimeout          time.Duration
}

func NewApplicationService(
	appRepo repository.ApplicationRepository,
	wfClient temporal.WorkflowClient,
	v *validator.Validate,
	draftTimeout time.Duration,
) *ApplicationServiceImpl {
	if v == nil {
		v = validator.New()
	}
	if draftTimeout <= 0 {
		draftTimeout = workflow.DefaultDraftTimeout
	}
	return &ApplicationServiceImpl{
		ApplicationRepository: appRepo,
		WorkflowClient:        wfClient,
		Validator:             v,
		DraftTimeout:          draftTimeout,
	}
}

func (s *ApplicationServiceImpl) validateApplicationID(applicationID string) (string, error) {
	trimmed := strings.TrimSpace(applicationID)
	if err := s.Validator.Var(trimmed, "required,uuid"); err != nil {
		return "", validationBadRequest("application_id", "application_id must be a valid UUID")
	}
	return trimmed, nil
}

func (s *ApplicationServiceImpl) requireDraftApplication(ctx context.Context, applicationID string) (*entity.Application, error) {
	id, err := s.validateApplicationID(applicationID)
	if err != nil {
		return nil, err
	}

	app, err := s.ApplicationRepository.FindByApplicationID(ctx, id)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to load application",
			slog.String("application_id", id),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if app.Status != entity.ApplicationStatusDraft {
		return nil, common.NewServiceError(common.ErrCode_Conflict, []common.ErrorDetail{
			{
				ErrorCode: "INVALID_STATE",
				Message:   "application can only be modified while in DRAFT status",
				Path:      "status",
			},
		})
	}

	return app, nil
}

func (s *ApplicationServiceImpl) signalStepBestEffort(ctx context.Context, applicationID string, step entity.OnboardingStep) {
	if s.WorkflowClient == nil {
		return
	}
	if err := s.WorkflowClient.SignalStepUpdated(ctx, applicationID, step); err != nil {
		slog.FromContext(ctx).Warn(logTag, "failed to signal workflow step update",
			slog.String("application_id", applicationID),
			slog.String("step", string(step)),
			slog.Err(err),
		)
	}
}

func generateApplicationID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	// Set UUID version 4 and RFC 4122 variant bits.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16],
	), nil
}

func trimOptionalString(v *string) *string {
	if v == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*v)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func validationBadRequest(path, message string) *common.ServiceError {
	return common.NewServiceError(common.ErrCode_BadRequest, []common.ErrorDetail{
		{
			ErrorCode: "VALIDATION_ERROR",
			Message:   message,
			Path:      path,
		},
	})
}

func deriveProgress(agg *entity.ApplicationAggregate) (entity.OnboardingStep, string) {
	switch agg.Application.Status {
	case entity.ApplicationStatusSubmitted:
		return entity.StepSubmitted, NextStepNone
	case entity.ApplicationStatusApproved:
		return entity.StepApproved, NextStepNone
	case entity.ApplicationStatusRejected:
		return entity.StepRejected, NextStepNone
	case entity.ApplicationStatusExpired:
		return entity.StepExpired, NextStepNone
	}

	if agg.Applicant == nil {
		return entity.StepStarted, NextStepApplicant
	}
	if len(agg.Addresses) == 0 {
		return entity.StepApplicantCompleted, NextStepAddresses
	}
	if agg.FinancialProfile == nil {
		return entity.StepAddressCompleted, NextStepFinancialProfile
	}
	if agg.FinancialProfile.BeneficialOwnerFlag && len(agg.BeneficialOwners) == 0 {
		return entity.StepFinancialCompleted, NextStepBeneficialOwners
	}
	if len(agg.KYCChecks) == 0 {
		if agg.FinancialProfile.BeneficialOwnerFlag {
			return entity.StepBeneficialOwnerCompleted, NextStepKYCChecks
		}
		return entity.StepFinancialCompleted, NextStepKYCChecks
	}
	return entity.StepKYCCompleted, NextStepSubmit
}
