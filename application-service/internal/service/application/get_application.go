package application

import (
	"context"
	"errors"
	"strings"

	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/model"
	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/common/slog"
)

func (s *ApplicationServiceImpl) GetByID(ctx context.Context, applicationID string) (*model.ApplicationDetailResponse, error) {
	id, err := s.validateApplicationID(applicationID)
	if err != nil {
		return nil, err
	}

	agg, err := s.ApplicationRepository.FindFullByApplicationID(ctx, id)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to get application by id",
			slog.String("application_id", id),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	return toApplicationDetailResponse(agg), nil
}

func (s *ApplicationServiceImpl) GetCurrentByUserID(ctx context.Context, userID string) (*model.ApplicationDetailResponse, error) {
	userID = strings.TrimSpace(userID)
	if err := s.Validator.Var(userID, "required,uuid"); err != nil {
		return nil, validationBadRequest("user_id", "user_id must be a valid UUID")
	}

	agg, err := s.ApplicationRepository.FindActiveByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to get active application by user_id",
			slog.String(slog.TagUserID, userID),
			slog.Err(err),
		)
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	return toApplicationDetailResponse(agg), nil
}

func toApplicationDetailResponse(agg *entity.ApplicationAggregate) *model.ApplicationDetailResponse {
	currentStep, nextStep := deriveProgress(agg)

	resp := &model.ApplicationDetailResponse{
		ApplicationID:    agg.Application.ApplicationID,
		UserID:           agg.Application.UserID,
		ProductCode:      agg.Application.ProductCode,
		AccountType:      agg.Application.AccountType,
		PurposeOfOpening: agg.Application.PurposeOfOpening,
		Status:           agg.Application.Status,
		CurrentStep:      currentStep,
		NextStep:         nextStep,
		SubmittedAt:      agg.Application.SubmittedAt,
		CreatedAt:        agg.Application.CreatedAt,
		UpdatedAt:        agg.Application.UpdatedAt,
	}

	if agg.Applicant != nil {
		resp.Applicant = &model.ApplicantResponse{
			ID:               agg.Applicant.ID,
			NIK:              agg.Applicant.NIK,
			FullName:         agg.Applicant.FullName,
			PlaceOfBirth:     agg.Applicant.PlaceOfBirth,
			DateOfBirth:      agg.Applicant.DateOfBirth.Format(dateLayout),
			Gender:           agg.Applicant.Gender,
			MaritalStatus:    agg.Applicant.MaritalStatus,
			Nationality:      agg.Applicant.Nationality,
			MotherMaidenName: agg.Applicant.MotherMaidenName,
			PhoneNumber:      agg.Applicant.PhoneNumber,
			Email:            agg.Applicant.Email,
			NPWP:             agg.Applicant.NPWP,
		}
	}

	if len(agg.Addresses) > 0 {
		resp.Addresses = make([]model.AddressResponse, 0, len(agg.Addresses))
		for _, a := range agg.Addresses {
			resp.Addresses = append(resp.Addresses, model.AddressResponse{
				ID:              a.ID,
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
	}

	if agg.FinancialProfile != nil {
		resp.FinancialProfile = &model.FinancialProfileResponse{
			ID:                          agg.FinancialProfile.ID,
			Occupation:                  agg.FinancialProfile.Occupation,
			EmploymentStatus:            agg.FinancialProfile.EmploymentStatus,
			CompanyName:                 agg.FinancialProfile.CompanyName,
			BusinessType:                agg.FinancialProfile.BusinessType,
			SourceOfFunds:               agg.FinancialProfile.SourceOfFunds,
			MonthlyIncomeRange:          agg.FinancialProfile.MonthlyIncomeRange,
			EstimatedMonthlyTransaction: agg.FinancialProfile.EstimatedMonthlyTransaction,
			BeneficialOwnerFlag:         agg.FinancialProfile.BeneficialOwnerFlag,
		}
	}

	if len(agg.BeneficialOwners) > 0 {
		resp.BeneficialOwners = make([]model.BeneficialOwnerResponse, 0, len(agg.BeneficialOwners))
		for _, bo := range agg.BeneficialOwners {
			resp.BeneficialOwners = append(resp.BeneficialOwners, model.BeneficialOwnerResponse{
				ID:            bo.ID,
				FullName:      bo.FullName,
				NIK:           bo.NIK,
				DateOfBirth:   bo.DateOfBirth.Format(dateLayout),
				Relationship:  bo.Relationship,
				SourceOfFunds: bo.SourceOfFunds,
			})
		}
	}

	if len(agg.KYCChecks) > 0 {
		resp.KYCChecks = make([]model.KYCCheckResponse, 0, len(agg.KYCChecks))
		for _, k := range agg.KYCChecks {
			resp.KYCChecks = append(resp.KYCChecks, model.KYCCheckResponse{
				ID:                   k.ID,
				DukcapilMatchStatus:  k.DukcapilMatchStatus,
				LivenessStatus:       k.LivenessStatus,
				LivenessScore:        k.LivenessScore,
				FaceMatchStatus:      k.FaceMatchStatus,
				FaceMatchScore:       k.FaceMatchScore,
				PEPStatus:            k.PEPStatus,
				AMLSanctionsStatus:   k.AMLSanctionsStatus,
				RiskRating:           k.RiskRating,
				ConsentAcceptedAt:    k.ConsentAcceptedAt,
				PrivacyPolicyVersion: k.PrivacyPolicyVersion,
				CreatedAt:            k.CreatedAt,
			})
		}
	}

	return resp
}
