package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/model"
	"github.com/regiewby/digibank/application-service/internal/temporal"
	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/common/slog"
)

// UpsertApplicant handles Step 5 (Review & save OCR-populated applicant info).
func (s *ApplicationServiceImpl) UpsertApplicant(ctx context.Context, applicationID string, req *model.UpsertApplicantRequest) (*model.StepUpdateResponse, error) {
	if req == nil {
		return nil, validationBadRequest("", "request body is required")
	}

	req.NIK = strings.TrimSpace(req.NIK)
	req.FullName = strings.TrimSpace(req.FullName)
	req.PlaceOfBirth = strings.TrimSpace(req.PlaceOfBirth)
	req.DateOfBirth = strings.TrimSpace(req.DateOfBirth)
	req.Gender = strings.ToUpper(strings.TrimSpace(req.Gender))
	req.MaritalStatus = strings.ToUpper(strings.TrimSpace(req.MaritalStatus))
	req.Nationality = entity.Nationality(strings.ToUpper(strings.TrimSpace(string(req.Nationality))))
	req.MotherMaidenName = strings.TrimSpace(req.MotherMaidenName)
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.NPWP = trimOptionalString(req.NPWP)

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}
	if !req.Nationality.IsValid() {
		return nil, validationBadRequest("nationality", "nationality must be WNI or WNA")
	}

	dob, err := time.Parse(dateLayout, req.DateOfBirth)
	if err != nil {
		return nil, validationBadRequest("date_of_birth", "date_of_birth must be in YYYY-MM-DD format")
	}

	app, err := s.requireDraftApplication(ctx, applicationID)
	if err != nil {
		return nil, err
	}

	applicant := &entity.Applicant{
		ApplicationID:    app.ApplicationID,
		NIK:              req.NIK,
		FullName:         req.FullName,
		PlaceOfBirth:     req.PlaceOfBirth,
		DateOfBirth:      dob,
		Gender:           req.Gender,
		MaritalStatus:    req.MaritalStatus,
		Nationality:      req.Nationality,
		MotherMaidenName: req.MotherMaidenName,
		PhoneNumber:      req.PhoneNumber,
		Email:            req.Email,
		NPWP:             req.NPWP,
	}

	if err := s.ApplicationRepository.UpsertApplicant(ctx, applicant); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to upsert applicant",
			slog.String("application_id", app.ApplicationID),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	s.signalStepBestEffort(ctx, app.ApplicationID, entity.StepApplicantCompleted)

	return &model.StepUpdateResponse{
		ApplicationID: app.ApplicationID,
		Status:        app.Status,
		CurrentStep:   entity.StepApplicantCompleted,
		NextStep:      NextStepAddresses,
	}, nil
}

// UpsertAddresses handles Step 6 (Verify & save KTP / DOMICILE / OFFICE addresses).
func (s *ApplicationServiceImpl) UpsertAddresses(ctx context.Context, applicationID string, req *model.UpsertAddressesRequest) (*model.StepUpdateResponse, error) {
	if req == nil {
		return nil, validationBadRequest("", "request body is required")
	}

	for i := range req.Addresses {
		req.Addresses[i].AddressType = entity.AddressType(strings.ToUpper(strings.TrimSpace(string(req.Addresses[i].AddressType))))
		req.Addresses[i].StreetAddress = strings.TrimSpace(req.Addresses[i].StreetAddress)
		req.Addresses[i].RT = trimOptionalString(req.Addresses[i].RT)
		req.Addresses[i].RW = trimOptionalString(req.Addresses[i].RW)
		req.Addresses[i].ProvinceCode = strings.TrimSpace(req.Addresses[i].ProvinceCode)
		req.Addresses[i].CityCode = strings.TrimSpace(req.Addresses[i].CityCode)
		req.Addresses[i].DistrictCode = strings.TrimSpace(req.Addresses[i].DistrictCode)
		req.Addresses[i].SubdistrictCode = strings.TrimSpace(req.Addresses[i].SubdistrictCode)
		req.Addresses[i].PostalCode = strings.TrimSpace(req.Addresses[i].PostalCode)
	}

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}

	seen := make(map[entity.AddressType]struct{}, len(req.Addresses))
	addresses := make([]*entity.Address, 0, len(req.Addresses))
	for i, a := range req.Addresses {
		if !a.AddressType.IsValid() {
			return nil, validationBadRequest(fmt.Sprintf("addresses[%d].address_type", i), "address_type must be KTP, DOMICILE, or OFFICE")
		}
		if _, dup := seen[a.AddressType]; dup {
			return nil, validationBadRequest(fmt.Sprintf("addresses[%d].address_type", i), fmt.Sprintf("duplicate address_type: %s", a.AddressType))
		}
		seen[a.AddressType] = struct{}{}

		addresses = append(addresses, &entity.Address{
			AddressType:     a.AddressType,
			StreetAddress:   a.StreetAddress,
			RT:              a.RT,
			RW:              a.RW,
			ProvinceCode:    a.ProvinceCode,
			CityCode:        a.CityCode,
			DistrictCode:    a.DistrictCode,
			SubdistrictCode: a.SubdistrictCode,
			PostalCode:      a.PostalCode,
		})
	}

	app, err := s.requireDraftApplication(ctx, applicationID)
	if err != nil {
		return nil, err
	}

	for _, addr := range addresses {
		addr.ApplicationID = app.ApplicationID
	}

	if err := s.ApplicationRepository.ReplaceAddresses(ctx, app.ApplicationID, addresses); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to save addresses",
			slog.String("application_id", app.ApplicationID),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	s.signalStepBestEffort(ctx, app.ApplicationID, entity.StepAddressCompleted)

	return &model.StepUpdateResponse{
		ApplicationID: app.ApplicationID,
		Status:        app.Status,
		CurrentStep:   entity.StepAddressCompleted,
		NextStep:      NextStepFinancialProfile,
	}, nil
}

// UpsertFinancialProfile handles Step 7 (Complete financial profile).
func (s *ApplicationServiceImpl) UpsertFinancialProfile(ctx context.Context, applicationID string, req *model.UpsertFinancialProfileRequest) (*model.StepUpdateResponse, error) {
	if req == nil {
		return nil, validationBadRequest("", "request body is required")
	}

	req.Occupation = strings.TrimSpace(req.Occupation)
	req.EmploymentStatus = strings.ToUpper(strings.TrimSpace(req.EmploymentStatus))
	req.CompanyName = trimOptionalString(req.CompanyName)
	req.BusinessType = trimOptionalString(req.BusinessType)
	req.SourceOfFunds = strings.TrimSpace(req.SourceOfFunds)
	req.MonthlyIncomeRange = strings.TrimSpace(req.MonthlyIncomeRange)
	req.EstimatedMonthlyTransaction = strings.TrimSpace(req.EstimatedMonthlyTransaction)

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}

	app, err := s.requireDraftApplication(ctx, applicationID)
	if err != nil {
		return nil, err
	}

	profile := &entity.FinancialProfile{
		ApplicationID:               app.ApplicationID,
		Occupation:                  req.Occupation,
		EmploymentStatus:            req.EmploymentStatus,
		CompanyName:                 req.CompanyName,
		BusinessType:                req.BusinessType,
		SourceOfFunds:               req.SourceOfFunds,
		MonthlyIncomeRange:          req.MonthlyIncomeRange,
		EstimatedMonthlyTransaction: req.EstimatedMonthlyTransaction,
		BeneficialOwnerFlag:         req.BeneficialOwnerFlag,
	}

	if err := s.ApplicationRepository.UpsertFinancialProfile(ctx, profile); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to upsert financial profile",
			slog.String("application_id", app.ApplicationID),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	s.signalStepBestEffort(ctx, app.ApplicationID, entity.StepFinancialCompleted)

	nextStep := NextStepKYCChecks
	if req.BeneficialOwnerFlag {
		nextStep = NextStepBeneficialOwners
	}

	return &model.StepUpdateResponse{
		ApplicationID: app.ApplicationID,
		Status:        app.Status,
		CurrentStep:   entity.StepFinancialCompleted,
		NextStep:      nextStep,
	}, nil
}

// UpsertBeneficialOwners handles Step 8 (Declare beneficial owners when beneficial_owner_flag is true).
func (s *ApplicationServiceImpl) UpsertBeneficialOwners(ctx context.Context, applicationID string, req *model.UpsertBeneficialOwnersRequest) (*model.StepUpdateResponse, error) {
	if req == nil {
		return nil, validationBadRequest("", "request body is required")
	}

	id, err := s.validateApplicationID(applicationID)
	if err != nil {
		return nil, err
	}

	for i := range req.BeneficialOwners {
		req.BeneficialOwners[i].FullName = strings.TrimSpace(req.BeneficialOwners[i].FullName)
		req.BeneficialOwners[i].NIK = strings.TrimSpace(req.BeneficialOwners[i].NIK)
		req.BeneficialOwners[i].DateOfBirth = strings.TrimSpace(req.BeneficialOwners[i].DateOfBirth)
		req.BeneficialOwners[i].Relationship = strings.TrimSpace(req.BeneficialOwners[i].Relationship)
		req.BeneficialOwners[i].SourceOfFunds = strings.TrimSpace(req.BeneficialOwners[i].SourceOfFunds)
	}

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}

	owners := make([]*entity.BeneficialOwner, 0, len(req.BeneficialOwners))
	for i, bo := range req.BeneficialOwners {
		dob, err := time.Parse(dateLayout, bo.DateOfBirth)
		if err != nil {
			return nil, validationBadRequest(fmt.Sprintf("beneficial_owners[%d].date_of_birth", i), "date_of_birth must be in YYYY-MM-DD format")
		}
		owners = append(owners, &entity.BeneficialOwner{
			ApplicationID: id,
			FullName:      bo.FullName,
			NIK:           bo.NIK,
			DateOfBirth:   dob,
			Relationship:  bo.Relationship,
			SourceOfFunds: bo.SourceOfFunds,
		})
	}

	agg, err := s.ApplicationRepository.FindFullByApplicationID(ctx, id)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to load application for beneficial owners",
			slog.String("application_id", id),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}
	if agg.Application.Status != entity.ApplicationStatusDraft {
		return nil, common.NewServiceError(common.ErrCode_Conflict, []common.ErrorDetail{
			{
				ErrorCode: "INVALID_STATE",
				Message:   "application can only be modified while in DRAFT status",
				Path:      "status",
			},
		})
	}
	if agg.FinancialProfile == nil || !agg.FinancialProfile.BeneficialOwnerFlag {
		return nil, validationBadRequest("beneficial_owner_flag", "financial_profile with beneficial_owner_flag=true is required before declaring beneficial owners")
	}

	if err := s.ApplicationRepository.ReplaceBeneficialOwners(ctx, agg.Application.ApplicationID, owners); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to save beneficial owners",
			slog.String("application_id", agg.Application.ApplicationID),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	s.signalStepBestEffort(ctx, agg.Application.ApplicationID, entity.StepBeneficialOwnerCompleted)

	return &model.StepUpdateResponse{
		ApplicationID: agg.Application.ApplicationID,
		Status:        agg.Application.Status,
		CurrentStep:   entity.StepBeneficialOwnerCompleted,
		NextStep:      NextStepKYCChecks,
	}, nil
}

// CreateKYCCheck handles Step 9 (Consent & selfie verification; supports retries).
func (s *ApplicationServiceImpl) CreateKYCCheck(ctx context.Context, applicationID string, req *model.CreateKYCCheckRequest) (*model.CreateKYCCheckResponse, error) {
	if req == nil {
		return nil, validationBadRequest("", "request body is required")
	}

	req.DukcapilMatchStatus = trimOptionalString(req.DukcapilMatchStatus)
	req.LivenessStatus = trimOptionalString(req.LivenessStatus)
	req.FaceMatchStatus = trimOptionalString(req.FaceMatchStatus)
	req.PEPStatus = trimOptionalString(req.PEPStatus)
	req.AMLSanctionsStatus = trimOptionalString(req.AMLSanctionsStatus)
	req.PrivacyPolicyVersion = strings.TrimSpace(req.PrivacyPolicyVersion)
	if req.RiskRating != nil {
		normalized := entity.RiskRating(strings.ToUpper(strings.TrimSpace(string(*req.RiskRating))))
		if normalized == "" {
			req.RiskRating = nil
		} else {
			req.RiskRating = &normalized
		}
	}

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}
	if req.RiskRating != nil && !req.RiskRating.IsValid() {
		return nil, validationBadRequest("risk_rating", "risk_rating must be LOW, MEDIUM, or HIGH")
	}

	app, err := s.requireDraftApplication(ctx, applicationID)
	if err != nil {
		return nil, err
	}

	policyVersion := req.PrivacyPolicyVersion
	check := &entity.KYCCheck{
		ApplicationID:        app.ApplicationID,
		DukcapilMatchStatus:  req.DukcapilMatchStatus,
		LivenessStatus:       req.LivenessStatus,
		LivenessScore:        req.LivenessScore,
		FaceMatchStatus:      req.FaceMatchStatus,
		FaceMatchScore:       req.FaceMatchScore,
		PEPStatus:            req.PEPStatus,
		AMLSanctionsStatus:   req.AMLSanctionsStatus,
		RiskRating:           req.RiskRating,
		ConsentAcceptedAt:    req.ConsentAcceptedAt,
		PrivacyPolicyVersion: &policyVersion,
	}

	if err := s.ApplicationRepository.CreateKYCCheck(ctx, check); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to create kyc check",
			slog.String("application_id", app.ApplicationID),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	s.signalStepBestEffort(ctx, app.ApplicationID, entity.StepKYCCompleted)

	return &model.CreateKYCCheckResponse{
		KYCCheckID:    check.ID,
		ApplicationID: app.ApplicationID,
		Status:        app.Status,
		CurrentStep:   entity.StepKYCCompleted,
		NextStep:      NextStepSubmit,
	}, nil
}

// Submit handles Step 10 (Validate all onboarding steps are completed and transition DRAFT -> SUBMITTED via Temporal).
func (s *ApplicationServiceImpl) Submit(ctx context.Context, applicationID string) (*model.SubmitApplicationResponse, error) {
	id, err := s.validateApplicationID(applicationID)
	if err != nil {
		return nil, err
	}

	agg, err := s.ApplicationRepository.FindFullByApplicationID(ctx, id)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to load application for submit",
			slog.String("application_id", id),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if agg.Application.Status != entity.ApplicationStatusDraft {
		return nil, common.NewServiceError(common.ErrCode_Conflict, []common.ErrorDetail{
			{
				ErrorCode: "INVALID_STATE",
				Message:   "only DRAFT applications can be submitted",
				Path:      "status",
			},
		})
	}

	if missing := validateReadyForSubmission(agg); len(missing) > 0 {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, missing)
	}

	if s.WorkflowClient == nil {
		slog.FromContext(ctx).Error(logTag, "temporal workflow client is not configured",
			slog.String("application_id", id),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if err := s.WorkflowClient.SignalSubmitApplication(ctx, id); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to signal application workflow submit",
			slog.String("application_id", id),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	now := time.Now().UTC()
	if err := s.ApplicationRepository.UpdateStatus(ctx, id, entity.ApplicationStatusSubmitted, &now); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to update application status to SUBMITTED",
			slog.String("application_id", id),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	return &model.SubmitApplicationResponse{
		ApplicationID: id,
		WorkflowID:    temporal.ApplicationWorkflowID(id),
		Status:        entity.ApplicationStatusSubmitted,
		CurrentStep:   entity.StepSubmitted,
		SubmittedAt:   now,
	}, nil
}

func validateReadyForSubmission(agg *entity.ApplicationAggregate) []common.ErrorDetail {
	var missing []common.ErrorDetail
	if agg.Applicant == nil {
		missing = append(missing, common.ErrorDetail{
			ErrorCode: "INCOMPLETE_STEP",
			Message:   "applicant information is required before submission",
			Path:      "applicant",
		})
	}
	if len(agg.Addresses) == 0 {
		missing = append(missing, common.ErrorDetail{
			ErrorCode: "INCOMPLETE_STEP",
			Message:   "at least one address is required before submission",
			Path:      "addresses",
		})
	}
	if agg.FinancialProfile == nil {
		missing = append(missing, common.ErrorDetail{
			ErrorCode: "INCOMPLETE_STEP",
			Message:   "financial profile is required before submission",
			Path:      "financial_profile",
		})
	} else if agg.FinancialProfile.BeneficialOwnerFlag && len(agg.BeneficialOwners) == 0 {
		missing = append(missing, common.ErrorDetail{
			ErrorCode: "INCOMPLETE_STEP",
			Message:   "beneficial owners are required when beneficial_owner_flag is true",
			Path:      "beneficial_owners",
		})
	}

	hasConsent := false
	for _, k := range agg.KYCChecks {
		if k.ConsentAcceptedAt != nil {
			hasConsent = true
			break
		}
	}
	if !hasConsent {
		missing = append(missing, common.ErrorDetail{
			ErrorCode: "INCOMPLETE_STEP",
			Message:   "KYC check with accepted consent is required before submission",
			Path:      "kyc_checks",
		})
	}

	return missing
}
