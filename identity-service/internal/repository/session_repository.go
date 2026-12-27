package repository

import (
	"context"

	"github.com/regiewby/digibank/identity-service/internal/entity"
)

//go:generate mockery --name=SessionRepository --output=./mock --outpkg=mock --filename=mock_session_repository.go
type SessionRepository interface {
	Create(ctx context.Context, session *entity.Session) error
	FindBySessionID(ctx context.Context, sessionID string) (*entity.Session, error)
	Update(ctx context.Context, session *entity.Session) error
}
