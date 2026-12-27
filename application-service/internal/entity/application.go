package entity

import "time"

type Application struct {
	ID               int64             `gorm:"column:id;primaryKey;autoIncrement"`
	ApplicationID    string            `gorm:"column:application_id"`
	UserID           string            `gorm:"column:user_id"`
	ProductCode      string            `gorm:"column:product_code"`
	AccountType      string            `gorm:"column:account_type"`
	PurposeOfOpening *string           `gorm:"column:purpose_of_opening"`
	Status           ApplicationStatus `gorm:"column:status"`
	SubmittedAt      *time.Time        `gorm:"column:submitted_at"`
	CreatedAt        time.Time         `gorm:"column:created_at"`
	UpdatedAt        time.Time         `gorm:"column:updated_at"`
}

func (a *Application) TableName() string {
	return "applications"
}

type ApplicationAggregate struct {
	Application      *Application
	Applicant        *Applicant
	Addresses        []*Address
	FinancialProfile *FinancialProfile
	BeneficialOwners []*BeneficialOwner
	KYCChecks        []*KYCCheck
}
