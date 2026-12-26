package user_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/model"
	"github.com/regiewby/digibank/identity-service/internal/service/user"
)

func TestUserService_BindDevice(t *testing.T) {
	ctx := newTestContext()
	now := time.Now().UTC()

	newSetup := func() (*user.UserServiceImpl, *stubUserRepo, *stubSessionRepo, *stubDeviceRepo) {
		userRepo := newStubUserRepo()
		otpRepo := newStubOTPRepo()
		sessionRepo := newStubSessionRepo()
		deviceRepo := newStubDeviceRepo()
		svc := user.NewUserService(userRepo, otpRepo, sessionRepo, deviceRepo, validator.New())
		phone := "+62881115556666"
		verifiedAt := now.Add(-1 * time.Minute)
		_ = userRepo.Create(ctx, &entity.User{
			UserID:          "u1",
			PhoneNumber:     &phone,
			PhoneVerifiedAt: &verifiedAt,
			Status:          entity.UserStatusActive,
		})
		_ = sessionRepo.Create(ctx, &entity.Session{
			SessionID: "sess-1",
			UserID:    "u1",
			Status:    entity.SessionStatusActive,
			ExpiresAt: now.Add(1 * time.Hour),
		})
		return svc, userRepo, sessionRepo, deviceRepo
	}

	t.Run("binds new device and updates existing device on re-bind", func(t *testing.T) {
		svc, _, _, deviceRepo := newSetup()

		resp, err := svc.BindDevice(ctx, &model.BindDeviceRequest{
			SessionID:  "sess-1",
			DeviceID:   "dev-001",
			DeviceName: "iPhone 16 Pro",
			DeviceType: entity.DeviceTypeIOS,
			OSVersion:  "iOS 18.2",
			AppVersion: "1.0.0",
			PushToken:  "fcm-token-1",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !resp.IsTrusted || resp.DeviceID != "dev-001" || resp.DeviceType != entity.DeviceTypeIOS {
			t.Fatalf("unexpected response: %+v", resp)
		}

		// Re-bind same device updates metadata cleanly
		resp2, err := svc.BindDevice(ctx, &model.BindDeviceRequest{
			SessionID:  "sess-1",
			DeviceID:   "dev-001",
			DeviceType: entity.DeviceTypeAndroid,
		})
		if err != nil {
			t.Fatalf("unexpected error on re-bind: %v", err)
		}
		if resp2.DeviceType != entity.DeviceTypeAndroid || deviceRepo.byKey["u1:dev-001"].DeviceName != nil {
			t.Fatalf("expected updated device record: %+v", deviceRepo.byKey["u1:dev-001"])
		}
	})

	t.Run("rejects invalid requests, unverified OTP user, blocked user, and invalid session", func(t *testing.T) {
		svc, userRepo, sessionRepo, _ := newSetup()

		if _, err := svc.BindDevice(ctx, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatalf("expected 400 on nil req")
		}
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "sess-1"}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatalf("expected 400 on missing required fields")
		}
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "sess-1", DeviceID: "d1", DeviceType: "DESKTOP"}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatalf("expected 400 on invalid device_type")
		}
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "missing", DeviceID: "d1", DeviceType: entity.DeviceTypeWeb}); common.AsServiceError(err).HTTPStatus != http.StatusUnauthorized {
			t.Fatalf("expected 401 on invalid session")
		}

		// Unverified identifier (neither phone nor email verified via OTP) -> 403
		userRepo.byID["u1"].PhoneVerifiedAt = nil
		userRepo.byID["u1"].EmailVerifiedAt = nil
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "sess-1", DeviceID: "d1", DeviceType: entity.DeviceTypeIOS}); common.AsServiceError(err).HTTPStatus != http.StatusForbidden {
			t.Fatalf("expected 403 when OTP not verified")
		}

		// Blocked user -> 403
		verified := now
		userRepo.byID["u1"].PhoneVerifiedAt = &verified
		userRepo.byID["u1"].Status = entity.UserStatusLocked
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "sess-1", DeviceID: "d1", DeviceType: entity.DeviceTypeIOS}); common.AsServiceError(err).HTTPStatus != http.StatusForbidden {
			t.Fatalf("expected 403 when user locked")
		}

		// Orphan session user -> 404
		_ = sessionRepo.Create(ctx, &entity.Session{SessionID: "orphan", UserID: "ghost", Status: entity.SessionStatusActive, ExpiresAt: now.Add(1 * time.Hour)})
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "orphan", DeviceID: "d1", DeviceType: entity.DeviceTypeIOS}); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
			t.Fatalf("expected 404 on orphan user")
		}
	})

	t.Run("returns 500 on repository errors", func(t *testing.T) {
		svc, userRepo, _, deviceRepo := newSetup()

		userRepo.findErr = errors.New("user db error")
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "sess-1", DeviceID: "d1", DeviceType: entity.DeviceTypeIOS}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 on user lookup failure")
		}
		userRepo.findErr = nil

		deviceRepo.findErr = errors.New("device db error")
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "sess-1", DeviceID: "d1", DeviceType: entity.DeviceTypeIOS}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 on device lookup failure")
		}
		deviceRepo.findErr = nil

		deviceRepo.createErr = errors.New("create error")
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "sess-1", DeviceID: "d1", DeviceType: entity.DeviceTypeIOS}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 on device create failure")
		}
		deviceRepo.createErr = nil

		// Create first, then fail update on re-bind
		_, _ = svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "sess-1", DeviceID: "d1", DeviceType: entity.DeviceTypeIOS})
		deviceRepo.updateErr = errors.New("update error")
		if _, err := svc.BindDevice(ctx, &model.BindDeviceRequest{SessionID: "sess-1", DeviceID: "d1", DeviceType: entity.DeviceTypeIOS}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 on device update failure")
		}
	})
}
