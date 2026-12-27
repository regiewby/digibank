package db

import (
	"context"

	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/repository"
	"gorm.io/gorm"
)

type sessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) repository.SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(ctx context.Context, session *entity.Session) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Create(session).Error)
}

func (r *sessionRepository) FindBySessionID(ctx context.Context, sessionID string) (*entity.Session, error) {
	var session entity.Session
	err := r.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		First(&session).Error
	if err != nil {
		return nil, data.TranslateMySQLError(err)
	}
	return &session, nil
}

func (r *sessionRepository) Update(ctx context.Context, session *entity.Session) error {
	return data.TranslateMySQLError(r.db.WithContext(ctx).Save(session).Error)
}
