package user_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/model"
	"github.com/regiewby/digibank/identity-service/internal/repository"
	"github.com/regiewby/digibank/identity-service/internal/service/user"
)

type stubUserRepo struct {
	byPhone   map[string]*entity.User
	byEmail   map[string]*entity.User
	createErr error
	findErr   error
}

func newStubUserRepo() *stubUserRepo {
	return &stubUserRepo{
		byPhone: make(map[string]*entity.User),
		byEmail: make(map[string]*entity.User),
	}
}

func (r *stubUserRepo) FindByPhoneNumber(_ context.Context, phoneNumber string) (*entity.User, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	u, ok := r.byPhone[phoneNumber]
	if !ok {
		return nil, data.ErrRecordNotFound
	}
	return u, nil
}

func (r *stubUserRepo) FindByEmail(_ context.Context, email string) (*entity.User, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	u, ok := r.byEmail[email]
	if !ok {
		return nil, data.ErrRecordNotFound
	}
	return u, nil
}

func (r *stubUserRepo) Create(_ context.Context, u *entity.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	if u.PhoneNumber != nil {
		r.byPhone[*u.PhoneNumber] = u
	}
	if u.Email != nil {
		r.byEmail[*u.Email] = u
	}
	return nil
}

func newTestContext() context.Context {
	logger := slog.New(slog.Config{
		LogLevel:  2,
		LogFormat: "text",
		Output:    io.Discard,
	})
	return slog.NewContext(context.Background(), logger)
}

func newTestService(repo repository.UserRepository) *user.UserServiceImpl {
	return user.NewUserService(repo, validator.New())
}

func TestUserService_Create(t *testing.T) {
	ctx := newTestContext()

	t.Run("returns BAD_REQUEST when request is nil", func(t *testing.T) {
		svc := newTestService(newStubUserRepo())

		_, err := svc.Create(ctx, nil)
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusBadRequest {
			t.Fatalf("expected 400 BAD_REQUEST, got %v", err)
		}
	})

	t.Run("returns BAD_REQUEST when required fields are empty", func(t *testing.T) {
		svc := newTestService(newStubUserRepo())

		_, err := svc.Create(ctx, &model.SignupRequest{})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusBadRequest {
			t.Fatalf("expected 400 BAD_REQUEST, got %v", err)
		}
	})

	t.Run("creates user with valid +62 phone number", func(t *testing.T) {
		repo := newStubUserRepo()
		svc := newTestService(repo)

		resp, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_PhoneNumber,
			Identifier: "+62881115556666",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil || !resp.Success {
			t.Fatalf("expected success=true, got %+v", resp)
		}

		saved := repo.byPhone["+62881115556666"]
		if saved == nil || saved.UserID == "" || saved.IdentifierType != entity.IdentifierType_PhoneNumber || saved.Status != entity.UserStatusPendingVerification {
			t.Fatalf("unexpected persisted user: %+v", saved)
		}
	})

	t.Run("creates user with valid email normalized to lowercase", func(t *testing.T) {
		repo := newStubUserRepo()
		svc := newTestService(repo)

		resp, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_Email,
			Identifier: "User@Digibank.io",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp == nil || !resp.Success {
			t.Fatalf("expected success=true, got %+v", resp)
		}
		if _, ok := repo.byEmail["user@digibank.io"]; !ok {
			t.Fatalf("expected lowercase email to be saved")
		}
	})

	t.Run("returns common BAD_REQUEST on invalid phone number", func(t *testing.T) {
		svc := newTestService(newStubUserRepo())

		_, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_PhoneNumber,
			Identifier: "+14155552671",
		})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusBadRequest {
			t.Fatalf("expected 400 BAD_REQUEST, got %v", err)
		}
	})

	t.Run("returns common BAD_REQUEST on invalid email", func(t *testing.T) {
		svc := newTestService(newStubUserRepo())

		_, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_Email,
			Identifier: "not-an-email",
		})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusBadRequest {
			t.Fatalf("expected 400 BAD_REQUEST, got %v", err)
		}
	})

	t.Run("returns common FORBIDDEN on unsupported identifier type", func(t *testing.T) {
		svc := newTestService(newStubUserRepo())

		_, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType("USERNAME"),
			Identifier: "regiewby",
		})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusForbidden {
			t.Fatalf("expected 403 FORBIDDEN, got %v", err)
		}
	})

	t.Run("returns common CONFLICT when phone number already exists", func(t *testing.T) {
		repo := newStubUserRepo()
		existingPhone := "+62881115556666"
		repo.byPhone[existingPhone] = &entity.User{UserID: "existing-id", PhoneNumber: &existingPhone}
		svc := newTestService(repo)

		_, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_PhoneNumber,
			Identifier: existingPhone,
		})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusConflict {
			t.Fatalf("expected 409 CONFLICT, got %v", err)
		}
	})

	t.Run("returns common CONFLICT when email already exists", func(t *testing.T) {
		repo := newStubUserRepo()
		existingEmail := "user@digibank.io"
		repo.byEmail[existingEmail] = &entity.User{UserID: "existing-id", Email: &existingEmail}
		svc := newTestService(repo)

		_, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_Email,
			Identifier: existingEmail,
		})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusConflict {
			t.Fatalf("expected 409 CONFLICT, got %v", err)
		}
	})

	t.Run("returns common INTERNAL_SERVER_ERROR on phone lookup failure", func(t *testing.T) {
		repo := newStubUserRepo()
		repo.findErr = errors.New("db connection lost")
		svc := newTestService(repo)

		_, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_PhoneNumber,
			Identifier: "+62881115556666",
		})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 INTERNAL_SERVER_ERROR, got %v", err)
		}
	})

	t.Run("returns common INTERNAL_SERVER_ERROR on email lookup failure", func(t *testing.T) {
		repo := newStubUserRepo()
		repo.findErr = errors.New("db connection lost")
		svc := newTestService(repo)

		_, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_Email,
			Identifier: "user@digibank.io",
		})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 INTERNAL_SERVER_ERROR, got %v", err)
		}
	})

	t.Run("returns common CONFLICT on race-condition duplicate entry during Create", func(t *testing.T) {
		repo := newStubUserRepo()
		repo.createErr = data.ErrDuplicateEntry
		svc := newTestService(repo)

		_, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_PhoneNumber,
			Identifier: "+62881115556666",
		})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusConflict {
			t.Fatalf("expected 409 CONFLICT, got %v", err)
		}
	})

	t.Run("returns common INTERNAL_SERVER_ERROR on unexpected Create failure", func(t *testing.T) {
		repo := newStubUserRepo()
		repo.createErr = errors.New("disk full")
		svc := newTestService(repo)

		_, err := svc.Create(ctx, &model.SignupRequest{
			Type:       entity.IdentifierType_PhoneNumber,
			Identifier: "+62881115556666",
		})
		svcErr := common.AsServiceError(err)
		if svcErr == nil || svcErr.HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 INTERNAL_SERVER_ERROR, got %v", err)
		}
	})
}
