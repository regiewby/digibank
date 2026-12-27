package entity

import "time"

type Nationality string

const (
	NationalityWNI Nationality = "WNI"
	NationalityWNA Nationality = "WNA"
)

func (n Nationality) IsValid() bool {
	return n == NationalityWNI || n == NationalityWNA
}

type AddressType string

const (
	AddressTypeKTP      AddressType = "KTP"
	AddressTypeDomicile AddressType = "DOMICILE"
	AddressTypeOffice   AddressType = "OFFICE"
)

func (a AddressType) IsValid() bool {
	switch a {
	case AddressTypeKTP, AddressTypeDomicile, AddressTypeOffice:
		return true
	default:
		return false
	}
}

type RiskRating string

const (
	RiskRatingLow    RiskRating = "LOW"
	RiskRatingMedium RiskRating = "MEDIUM"
	RiskRatingHigh   RiskRating = "HIGH"
)

func (r RiskRating) IsValid() bool {
	switch r {
	case RiskRatingLow, RiskRatingMedium, RiskRatingHigh:
		return true
	default:
		return false
	}
}

type Applicant struct {
	ID               int64       `gorm:"column:id;primaryKey;autoIncrement"`
	ApplicationID    string      `gorm:"column:application_id"`
	NIK              string      `gorm:"column:nik"`
	FullName         string      `gorm:"column:full_name"`
	PlaceOfBirth     string      `gorm:"column:place_of_birth"`
	DateOfBirth      time.Time   `gorm:"column:date_of_birth"`
	Gender           string      `gorm:"column:gender"`
	MaritalStatus    string      `gorm:"column:marital_status"`
	Nationality      Nationality `gorm:"column:nationality"`
	MotherMaidenName string      `gorm:"column:mother_maiden_name"`
	PhoneNumber      string      `gorm:"column:phone_number"`
	Email            string      `gorm:"column:email"`
	NPWP             *string     `gorm:"column:npwp"`
	CreatedAt        time.Time   `gorm:"column:created_at"`
	UpdatedAt        time.Time   `gorm:"column:updated_at"`
}

func (a *Applicant) TableName() string {
	return "applicants"
}

type Address struct {
	ID              int64       `gorm:"column:id;primaryKey;autoIncrement"`
	ApplicationID   string      `gorm:"column:application_id"`
	AddressType     AddressType `gorm:"column:address_type"`
	StreetAddress   string      `gorm:"column:street_address"`
	RT              *string     `gorm:"column:rt"`
	RW              *string     `gorm:"column:rw"`
	ProvinceCode    string      `gorm:"column:province_code"`
	CityCode        string      `gorm:"column:city_code"`
	DistrictCode    string      `gorm:"column:district_code"`
	SubdistrictCode string      `gorm:"column:subdistrict_code"`
	PostalCode      string      `gorm:"column:postal_code"`
	CreatedAt       time.Time   `gorm:"column:created_at"`
	UpdatedAt       time.Time   `gorm:"column:updated_at"`
}

func (a *Address) TableName() string {
	return "addresses"
}

type FinancialProfile struct {
	ID                          int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ApplicationID               string    `gorm:"column:application_id"`
	Occupation                  string    `gorm:"column:occupation"`
	EmploymentStatus            string    `gorm:"column:employment_status"`
	CompanyName                 *string   `gorm:"column:company_name"`
	BusinessType                *string   `gorm:"column:business_type"`
	SourceOfFunds               string    `gorm:"column:source_of_funds"`
	MonthlyIncomeRange          string    `gorm:"column:monthly_income_range"`
	EstimatedMonthlyTransaction string    `gorm:"column:estimated_monthly_transaction"`
	BeneficialOwnerFlag         bool      `gorm:"column:beneficial_owner_flag"`
	CreatedAt                   time.Time `gorm:"column:created_at"`
	UpdatedAt                   time.Time `gorm:"column:updated_at"`
}

func (f *FinancialProfile) TableName() string {
	return "financial_profiles"
}

type BeneficialOwner struct {
	ID            int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ApplicationID string    `gorm:"column:application_id"`
	FullName      string    `gorm:"column:full_name"`
	NIK           string    `gorm:"column:nik"`
	DateOfBirth   time.Time `gorm:"column:date_of_birth"`
	Relationship  string    `gorm:"column:relationship"`
	SourceOfFunds string    `gorm:"column:source_of_funds"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

func (b *BeneficialOwner) TableName() string {
	return "beneficial_owners"
}

type KYCCheck struct {
	ID                   int64       `gorm:"column:id;primaryKey;autoIncrement"`
	ApplicationID        string      `gorm:"column:application_id"`
	DukcapilMatchStatus  *string     `gorm:"column:dukcapil_match_status"`
	LivenessStatus       *string     `gorm:"column:liveness_status"`
	LivenessScore        *float64    `gorm:"column:liveness_score"`
	FaceMatchStatus      *string     `gorm:"column:face_match_status"`
	FaceMatchScore       *float64    `gorm:"column:face_match_score"`
	PEPStatus            *string     `gorm:"column:pep_status"`
	AMLSanctionsStatus   *string     `gorm:"column:aml_sanctions_status"`
	RiskRating           *RiskRating `gorm:"column:risk_rating"`
	ConsentAcceptedAt    *time.Time  `gorm:"column:consent_accepted_at"`
	PrivacyPolicyVersion *string     `gorm:"column:privacy_policy_version"`
	CreatedAt            time.Time   `gorm:"column:created_at"`
}

func (k *KYCCheck) TableName() string {
	return "kyc_checks"
}
