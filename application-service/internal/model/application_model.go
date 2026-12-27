package model

import (
	"time"

	"github.com/regiewby/digibank/application-service/internal/entity"
)

// Step 4: Start DRAFT application.
type CreateApplicationRequest struct {
	UserID           string  `json:"user_id" validate:"required,uuid"`
	ProductCode      string  `json:"product_code" validate:"required,max=50"`
	AccountType      string  `json:"account_type" validate:"required,max=50"`
	PurposeOfOpening *string `json:"purpose_of_opening,omitempty" validate:"omitempty,max=100"`
}

type CreateApplicationResponse struct {
	ApplicationID string                   `json:"application_id"`
	UserID        string                   `json:"user_id"`
	WorkflowID    string                   `json:"workflow_id"`
	RunID         string                   `json:"run_id"`
	Status        entity.ApplicationStatus `json:"status"`
	CurrentStep   entity.OnboardingStep    `json:"current_step"`
	NextStep      string                   `json:"next_step"`
}

// Step 5: Review & save OCR-populated applicant info.
type UpsertApplicantRequest struct {
	NIK              string             `json:"nik" validate:"required,max=255"`
	FullName         string             `json:"full_name" validate:"required,max=255"`
	PlaceOfBirth     string             `json:"place_of_birth" validate:"required,max=100"`
	DateOfBirth      string             `json:"date_of_birth" validate:"required"`
	Gender           string             `json:"gender" validate:"required,max=20"`
	MaritalStatus    string             `json:"marital_status" validate:"required,max=30"`
	Nationality      entity.Nationality `json:"nationality" validate:"required"`
	MotherMaidenName string             `json:"mother_maiden_name" validate:"required,max=255"`
	PhoneNumber      string             `json:"phone_number" validate:"required,max=30"`
	Email            string             `json:"email" validate:"required,email,max=255"`
	NPWP             *string            `json:"npwp,omitempty" validate:"omitempty,max=50"`
}

// Step 6: Verify & save addresses (KTP, DOMICILE, OFFICE).
type UpsertAddressesRequest struct {
	Addresses []AddressInput `json:"addresses" validate:"required,min=1,dive"`
}

type AddressInput struct {
	AddressType     entity.AddressType `json:"address_type" validate:"required"`
	StreetAddress   string             `json:"street_address" validate:"required,max=500"`
	RT              *string            `json:"rt,omitempty" validate:"omitempty,max=10"`
	RW              *string            `json:"rw,omitempty" validate:"omitempty,max=10"`
	ProvinceCode    string             `json:"province_code" validate:"required,max=20"`
	CityCode        string             `json:"city_code" validate:"required,max=20"`
	DistrictCode    string             `json:"district_code" validate:"required,max=20"`
	SubdistrictCode string             `json:"subdistrict_code" validate:"required,max=20"`
	PostalCode      string             `json:"postal_code" validate:"required,max=10"`
}

// Step 7: Complete financial profile.
type UpsertFinancialProfileRequest struct {
	Occupation                  string  `json:"occupation" validate:"required,max=100"`
	EmploymentStatus            string  `json:"employment_status" validate:"required,max=50"`
	CompanyName                 *string `json:"company_name,omitempty" validate:"omitempty,max=255"`
	BusinessType                *string `json:"business_type,omitempty" validate:"omitempty,max=100"`
	SourceOfFunds               string  `json:"source_of_funds" validate:"required,max=100"`
	MonthlyIncomeRange          string  `json:"monthly_income_range" validate:"required,max=50"`
	EstimatedMonthlyTransaction string  `json:"estimated_monthly_transaction" validate:"required,max=50"`
	BeneficialOwnerFlag         bool    `json:"beneficial_owner_flag"`
}

// Step 8: Declare beneficial owner(s) (when beneficial_owner_flag is true).
type UpsertBeneficialOwnersRequest struct {
	BeneficialOwners []BeneficialOwnerInput `json:"beneficial_owners" validate:"required,min=1,dive"`
}

type BeneficialOwnerInput struct {
	FullName      string `json:"full_name" validate:"required,max=255"`
	NIK           string `json:"nik" validate:"required,max=255"`
	DateOfBirth   string `json:"date_of_birth" validate:"required"`
	Relationship  string `json:"relationship" validate:"required,max=100"`
	SourceOfFunds string `json:"source_of_funds" validate:"required,max=100"`
}

// Step 9: Consent & selfie / KYC verification (supports retries).
type CreateKYCCheckRequest struct {
	DukcapilMatchStatus  *string            `json:"dukcapil_match_status,omitempty" validate:"omitempty,max=30"`
	LivenessStatus       *string            `json:"liveness_status,omitempty" validate:"omitempty,max=30"`
	LivenessScore        *float64           `json:"liveness_score,omitempty"`
	FaceMatchStatus      *string            `json:"face_match_status,omitempty" validate:"omitempty,max=30"`
	FaceMatchScore       *float64           `json:"face_match_score,omitempty"`
	PEPStatus            *string            `json:"pep_status,omitempty" validate:"omitempty,max=30"`
	AMLSanctionsStatus   *string            `json:"aml_sanctions_status,omitempty" validate:"omitempty,max=30"`
	RiskRating           *entity.RiskRating `json:"risk_rating,omitempty"`
	ConsentAcceptedAt    *time.Time         `json:"consent_accepted_at" validate:"required"`
	PrivacyPolicyVersion string             `json:"privacy_policy_version" validate:"required,max=50"`
}

type StepUpdateResponse struct {
	ApplicationID string                   `json:"application_id"`
	Status        entity.ApplicationStatus `json:"status"`
	CurrentStep   entity.OnboardingStep    `json:"current_step"`
	NextStep      string                   `json:"next_step"`
}

type CreateKYCCheckResponse struct {
	KYCCheckID    int64                    `json:"kyc_check_id"`
	ApplicationID string                   `json:"application_id"`
	Status        entity.ApplicationStatus `json:"status"`
	CurrentStep   entity.OnboardingStep    `json:"current_step"`
	NextStep      string                   `json:"next_step"`
}

// Step 10: Final submission response.
type SubmitApplicationResponse struct {
	ApplicationID string                   `json:"application_id"`
	WorkflowID    string                   `json:"workflow_id"`
	Status        entity.ApplicationStatus `json:"status"`
	CurrentStep   entity.OnboardingStep    `json:"current_step"`
	SubmittedAt   time.Time                `json:"submitted_at"`
}

// Resume / inspect response (GET /api/v1/applications/:id & GET /api/v1/applications/current).
type ApplicationDetailResponse struct {
	ApplicationID    string                    `json:"application_id"`
	UserID           string                    `json:"user_id"`
	ProductCode      string                    `json:"product_code"`
	AccountType      string                    `json:"account_type"`
	PurposeOfOpening *string                   `json:"purpose_of_opening,omitempty"`
	Status           entity.ApplicationStatus  `json:"status"`
	CurrentStep      entity.OnboardingStep     `json:"current_step"`
	NextStep         string                    `json:"next_step"`
	SubmittedAt      *time.Time                `json:"submitted_at,omitempty"`
	CreatedAt        time.Time                 `json:"created_at"`
	UpdatedAt        time.Time                 `json:"updated_at"`
	Applicant        *ApplicantResponse        `json:"applicant,omitempty"`
	Addresses        []AddressResponse         `json:"addresses,omitempty"`
	FinancialProfile *FinancialProfileResponse `json:"financial_profile,omitempty"`
	BeneficialOwners []BeneficialOwnerResponse `json:"beneficial_owners,omitempty"`
	KYCChecks        []KYCCheckResponse        `json:"kyc_checks,omitempty"`
}

type ApplicantResponse struct {
	ID               int64              `json:"id"`
	NIK              string             `json:"nik"`
	FullName         string             `json:"full_name"`
	PlaceOfBirth     string             `json:"place_of_birth"`
	DateOfBirth      string             `json:"date_of_birth"`
	Gender           string             `json:"gender"`
	MaritalStatus    string             `json:"marital_status"`
	Nationality      entity.Nationality `json:"nationality"`
	MotherMaidenName string             `json:"mother_maiden_name"`
	PhoneNumber      string             `json:"phone_number"`
	Email            string             `json:"email"`
	NPWP             *string            `json:"npwp,omitempty"`
}

type AddressResponse struct {
	ID              int64              `json:"id"`
	AddressType     entity.AddressType `json:"address_type"`
	StreetAddress   string             `json:"street_address"`
	RT              *string            `json:"rt,omitempty"`
	RW              *string            `json:"rw,omitempty"`
	ProvinceCode    string             `json:"province_code"`
	CityCode        string             `json:"city_code"`
	DistrictCode    string             `json:"district_code"`
	SubdistrictCode string             `json:"subdistrict_code"`
	PostalCode      string             `json:"postal_code"`
}

type FinancialProfileResponse struct {
	ID                          int64   `json:"id"`
	Occupation                  string  `json:"occupation"`
	EmploymentStatus            string  `json:"employment_status"`
	CompanyName                 *string `json:"company_name,omitempty"`
	BusinessType                *string `json:"business_type,omitempty"`
	SourceOfFunds               string  `json:"source_of_funds"`
	MonthlyIncomeRange          string  `json:"monthly_income_range"`
	EstimatedMonthlyTransaction string  `json:"estimated_monthly_transaction"`
	BeneficialOwnerFlag         bool    `json:"beneficial_owner_flag"`
}

type BeneficialOwnerResponse struct {
	ID            int64  `json:"id"`
	FullName      string `json:"full_name"`
	NIK           string `json:"nik"`
	DateOfBirth   string `json:"date_of_birth"`
	Relationship  string `json:"relationship"`
	SourceOfFunds string `json:"source_of_funds"`
}

type KYCCheckResponse struct {
	ID                   int64              `json:"id"`
	DukcapilMatchStatus  *string            `json:"dukcapil_match_status,omitempty"`
	LivenessStatus       *string            `json:"liveness_status,omitempty"`
	LivenessScore        *float64           `json:"liveness_score,omitempty"`
	FaceMatchStatus      *string            `json:"face_match_status,omitempty"`
	FaceMatchScore       *float64           `json:"face_match_score,omitempty"`
	PEPStatus            *string            `json:"pep_status,omitempty"`
	AMLSanctionsStatus   *string            `json:"aml_sanctions_status,omitempty"`
	RiskRating           *entity.RiskRating `json:"risk_rating,omitempty"`
	ConsentAcceptedAt    *time.Time         `json:"consent_accepted_at,omitempty"`
	PrivacyPolicyVersion *string            `json:"privacy_policy_version,omitempty"`
	CreatedAt            time.Time          `json:"created_at"`
}
