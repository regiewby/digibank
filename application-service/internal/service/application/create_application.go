package application

import (
	"context"
	"errors"
	"strings"

	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/model"
	"github.com/regiewby/digibank/application-service/internal/temporal/workflow"
	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/common/slog"
)

func (s *ApplicationServiceImpl) Create(ctx context.Context, req *model.CreateApplicationRequest) (*model.CreateApplicationResponse, error) {
	if req == nil {
		return nil, validationBadRequest("", "request body is required")
	}

	req.UserID = strings.TrimSpace(req.UserID)
	req.ProductCode = strings.ToUpper(strings.TrimSpace(req.ProductCode))
	req.AccountType = strings.ToUpper(strings.TrimSpace(req.AccountType))
	req.PurposeOfOpening = trimOptionalString(req.PurposeOfOpening)

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}

	existing, err := s.ApplicationRepository.FindActiveByUserAndProduct(ctx, req.UserID, req.ProductCode)
	if err != nil && !errors.Is(err, data.ErrRecordNotFound) {
		slog.FromContext(ctx).Error(logTag, "failed to lookup active application",
			slog.String(slog.TagUserID, req.UserID),
			slog.String("product_code", req.ProductCode),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}
	if existing != nil {
		return nil, common.NewServiceError(common.ErrCode_Conflict, nil)
	}

	appUUID, err := generateApplicationID()
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to generate application id", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	newApp := &entity.Application{
		ApplicationID:    appUUID,
		UserID:           req.UserID,
		ProductCode:      req.ProductCode,
		AccountType:      req.AccountType,
		PurposeOfOpening: req.PurposeOfOpening,
		Status:           entity.ApplicationStatusDraft,
	}

	if err := s.ApplicationRepository.Create(ctx, newApp); err != nil {
		if errors.Is(err, data.ErrDuplicateEntry) {
			return nil, common.NewServiceError(common.ErrCode_Conflict, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to create application",
			slog.String(slog.TagUserID, req.UserID),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if s.WorkflowClient == nil {
		s.compensateFailedWorkflowStart(ctx, newApp.ApplicationID)
		slog.FromContext(ctx).Error(logTag, "temporal workflow client is not configured",
			slog.String("application_id", newApp.ApplicationID),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	exec, err := s.WorkflowClient.StartApplicationWorkflow(ctx, workflow.ApplicationWorkflowInput{
		ApplicationID: newApp.ApplicationID,
		UserID:        newApp.UserID,
		ProductCode:   newApp.ProductCode,
		AccountType:   newApp.AccountType,
		DraftTimeout:  s.DraftTimeout,
	})
	if err != nil {
		s.compensateFailedWorkflowStart(ctx, newApp.ApplicationID)
		slog.FromContext(ctx).Error(logTag, "failed to start application onboarding workflow",
			slog.String("application_id", newApp.ApplicationID),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	slog.FromContext(ctx).Info(logTag, "application draft created and workflow started",
		slog.String("application_id", newApp.ApplicationID),
		slog.String(slog.TagUserID, newApp.UserID),
		slog.String("product_code", newApp.ProductCode),
		slog.String("workflow_id", exec.WorkflowID),
		slog.String("run_id", exec.RunID),
	)

	return &model.CreateApplicationResponse{
		ApplicationID: newApp.ApplicationID,
		UserID:        newApp.UserID,
		WorkflowID:    exec.WorkflowID,
		RunID:         exec.RunID,
		Status:        newApp.Status,
		CurrentStep:   entity.StepStarted,
		NextStep:      NextStepApplicant,
	}, nil
}

func (s *ApplicationServiceImpl) compensateFailedWorkflowStart(ctx context.Context, applicationID string) {
	if err := s.ApplicationRepository.Delete(ctx, applicationID); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to compensate draft application after workflow start failure",
			slog.String("application_id", applicationID),
			slog.Err(err),
		)
	}
}
