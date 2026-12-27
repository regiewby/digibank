package db

import (
	"context"
	"errors"
	"time"

	"github.com/regiewby/digibank/application-service/internal/entity"
	"github.com/regiewby/digibank/application-service/internal/repository"
	"github.com/regiewby/digibank/common/data"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type applicationRepository struct {
	db *gorm.DB
}

func NewApplicationRepository(db *gorm.DB) repository.ApplicationRepository {
	return &applicationRepository{db: db}
}

func (r *applicationRepository) Create(ctx context.Context, application *entity.Application) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Create(application).Error)
}

func (r *applicationRepository) FindByApplicationID(ctx context.Context, applicationID string) (*entity.Application, error) {
	var app entity.Application
	err := r.db.WithContext(ctx).
		Where("application_id = ?", applicationID).
		First(&app).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return &app, nil
}

func (r *applicationRepository) FindFullByApplicationID(ctx context.Context, applicationID string) (*entity.ApplicationAggregate, error) {
	app, err := r.FindByApplicationID(ctx, applicationID)
	if err != nil {
		return nil, err
	}
	return r.loadAggregate(ctx, app)
}

func (r *applicationRepository) FindActiveByUserID(ctx context.Context, userID string) (*entity.ApplicationAggregate, error) {
	var app entity.Application
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND `status` IN ?", userID, []entity.ApplicationStatus{
			entity.ApplicationStatusDraft,
			entity.ApplicationStatusSubmitted,
		}).
		Order("created_at DESC").
		First(&app).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return r.loadAggregate(ctx, &app)
}

func (r *applicationRepository) loadAggregate(ctx context.Context, app *entity.Application) (*entity.ApplicationAggregate, error) {
	agg := &entity.ApplicationAggregate{
		Application: app,
	}

	var applicant entity.Applicant
	err := r.db.WithContext(ctx).Where("application_id = ?", app.ApplicationID).First(&applicant).Error
	if err == nil {
		agg.Applicant = &applicant
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, data.TranslateMySQLError(err)
	}

	var addresses []*entity.Address
	if err := r.db.WithContext(ctx).Where("application_id = ?", app.ApplicationID).Order("id ASC").Find(&addresses).Error; err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	agg.Addresses = addresses

	var profile entity.FinancialProfile
	err = r.db.WithContext(ctx).Where("application_id = ?", app.ApplicationID).First(&profile).Error
	if err == nil {
		agg.FinancialProfile = &profile
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, data.TranslateMySQLError(err)
	}

	var owners []*entity.BeneficialOwner
	if err := r.db.WithContext(ctx).Where("application_id = ?", app.ApplicationID).Order("id ASC").Find(&owners).Error; err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	agg.BeneficialOwners = owners

	var checks []*entity.KYCCheck
	if err := r.db.WithContext(ctx).Where("application_id = ?", app.ApplicationID).Order("created_at ASC, id ASC").Find(&checks).Error; err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	agg.KYCChecks = checks

	return agg, nil
}

func (r *applicationRepository) FindActiveByUserAndProduct(ctx context.Context, userID string, productCode string) (*entity.Application, error) {
	var app entity.Application
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND product_code = ? AND `status` IN ?", userID, productCode, []entity.ApplicationStatus{
			entity.ApplicationStatusDraft,
			entity.ApplicationStatusSubmitted,
		}).
		First(&app).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return &app, nil
}

func (r *applicationRepository) UpsertApplicant(ctx context.Context, applicant *entity.Applicant) error {
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "application_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"nik",
			"full_name",
			"place_of_birth",
			"date_of_birth",
			"gender",
			"marital_status",
			"nationality",
			"mother_maiden_name",
			"phone_number",
			"email",
			"npwp",
			"updated_at",
		}),
	}).Create(applicant).Error
	return data.TranslateMySQLError(err)
}

func (r *applicationRepository) ReplaceAddresses(ctx context.Context, applicationID string, addresses []*entity.Address) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("application_id = ?", applicationID).Delete(&entity.Address{}).Error; err != nil {
			return err
		}
		if len(addresses) == 0 {
			return nil
		}
		for _, addr := range addresses {
			addr.ApplicationID = applicationID
		}
		return tx.Create(&addresses).Error
	})
	return data.TranslateMySQLError(err)
}

func (r *applicationRepository) UpsertFinancialProfile(ctx context.Context, profile *entity.FinancialProfile) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "application_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"occupation",
				"employment_status",
				"company_name",
				"business_type",
				"source_of_funds",
				"monthly_income_range",
				"estimated_monthly_transaction",
				"beneficial_owner_flag",
				"updated_at",
			}),
		}).Create(profile).Error; err != nil {
			return err
		}

		// Clear stale beneficial owners if user toggled beneficial_owner_flag back to false.
		if !profile.BeneficialOwnerFlag {
			if err := tx.Where("application_id = ?", profile.ApplicationID).Delete(&entity.BeneficialOwner{}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return data.TranslateMySQLError(err)
}

func (r *applicationRepository) ReplaceBeneficialOwners(ctx context.Context, applicationID string, owners []*entity.BeneficialOwner) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("application_id = ?", applicationID).Delete(&entity.BeneficialOwner{}).Error; err != nil {
			return err
		}
		if len(owners) == 0 {
			return nil
		}
		for _, owner := range owners {
			owner.ApplicationID = applicationID
		}
		return tx.Create(&owners).Error
	})
	return data.TranslateMySQLError(err)
}

func (r *applicationRepository) CreateKYCCheck(ctx context.Context, check *entity.KYCCheck) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Create(check).Error)
}

func (r *applicationRepository) UpdateStatus(ctx context.Context, applicationID string, status entity.ApplicationStatus, submittedAt *time.Time) error {
	updates := map[string]any{
		"status": status,
	}
	if submittedAt != nil {
		updates["submitted_at"] = *submittedAt
	}

	result := r.db.WithContext(ctx).
		Model(&entity.Application{}).
		Where("application_id = ?", applicationID).
		Updates(updates)
	if result.Error != nil {
		return data.TranslateMySQLError(result.Error)
	}
	if result.RowsAffected == 0 {
		return data.ErrRecordNotFound
	}
	return nil
}

func (r *applicationRepository) FindExpiredDraftIDs(ctx context.Context, olderThan time.Time) ([]string, error) {
	var ids []string
	err := r.db.WithContext(ctx).
		Model(&entity.Application{}).
		Where("`status` = ? AND created_at < ?", entity.ApplicationStatusDraft, olderThan).
		Pluck("application_id", &ids).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return ids, nil
}

func (r *applicationRepository) ExpireDraftApplications(ctx context.Context, olderThan time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&entity.Application{}).
		Where("`status` = ? AND created_at < ?", entity.ApplicationStatusDraft, olderThan).
		Update("status", entity.ApplicationStatusExpired)
	if result.Error != nil {
		return 0, data.TranslateMySQLError(result.Error)
	}
	return result.RowsAffected, nil
}

func (r *applicationRepository) Delete(ctx context.Context, applicationID string) error {
	result := r.db.WithContext(ctx).
		Where("application_id = ?", applicationID).
		Delete(&entity.Application{})
	if result.Error != nil {
		return data.TranslateMySQLError(result.Error)
	}
	return nil
}
