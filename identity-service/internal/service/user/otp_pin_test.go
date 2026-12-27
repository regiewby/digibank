package user_test

import (
	"context"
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

func newFullTestService() (*user.UserServiceImpl, *stubUserRepo, *stubOTPRepo, *stubSessionRepo) {
	userRepo := newStubUserRepo()
	otpRepo := newStubOTPRepo()
	sessionRepo := newStubSessionRepo()
	deviceRepo := newStubDeviceRepo()
	svc := user.NewUserService(userRepo, otpRepo, sessionRepo, deviceRepo, validator.New())
	return svc, userRepo, otpRepo, sessionRepo
}

func TestEndToEnd_Signup_OTP_CreatePIN_LoginMFA(t *testing.T) {
	ctx := newTestContext()
	svc, userRepo, _, _ := newFullTestService()

	var capturedCode string
	svc.OTPDelivery = func(_ context.Context, _ string, _ entity.OTPChannel, code string) error {
		capturedCode = code
		return nil
	}

	// 1. Signup
	if _, err := svc.Create(ctx, &model.SignupRequest{
		Type:       entity.IdentifierType_PhoneNumber,
		Identifier: "+62881115556666",
	}); err != nil {
		t.Fatalf("signup failed: %v", err)
	}

	// 2. Request OTP (first login / signup verification — no session yet)
	otpResp, err := svc.RequestOTP(ctx, &model.RequestOTPRequest{
		Type:       entity.IdentifierType_PhoneNumber,
		Identifier: "+62881115556666",
		Purpose:    entity.OTPPurposeSignup,
	})
	if err != nil {
		t.Fatalf("request OTP failed: %v", err)
	}
	if otpResp.ChallengeID == "" || otpResp.ExpiresIn != 300 || len(capturedCode) != 6 {
		t.Fatalf("unexpected OTP response: %+v code=%q", otpResp, capturedCode)
	}

	// 3. Verify OTP -> activates user & creates session
	authResp, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{
		ChallengeID: otpResp.ChallengeID,
		Code:        capturedCode,
	})
	if err != nil {
		t.Fatalf("verify OTP failed: %v", err)
	}
	if authResp.SessionID == "" || authResp.AccessToken == "" || authResp.RefreshToken == "" || authResp.HasPIN {
		t.Fatalf("unexpected auth response: %+v", authResp)
	}

	// Verify Bearer JWT parses back to the same session ID
	parsedSID, err := user.ParseSessionIDFromBearer(authResp.AccessToken, svc.TokenSecret, time.Now().UTC())
	if err != nil || parsedSID != authResp.SessionID {
		t.Fatalf("expected parsed session_id %q, got %q (err=%v)", authResp.SessionID, parsedSID, err)
	}

	savedUser := userRepo.byPhone["+62881115556666"]
	if savedUser.Status != entity.UserStatusActive || savedUser.PhoneVerifiedAt == nil {
		t.Fatalf("expected user active & phone verified: %+v", savedUser)
	}

	// 4. Create 6-digit PIN using active session
	pinResp, err := svc.CreatePIN(ctx, &model.CreatePINRequest{
		SessionID: authResp.SessionID,
		PIN:       "123456",
	})
	if err != nil || !pinResp.Success {
		t.Fatalf("create PIN failed: resp=%+v err=%v", pinResp, err)
	}

	// Creating PIN a second time returns 409 CONFLICT
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{
		SessionID: authResp.SessionID,
		PIN:       "654321",
	}); common.AsServiceError(err) == nil || common.AsServiceError(err).HTTPStatus != http.StatusConflict {
		t.Fatalf("expected 409 conflict on duplicate PIN creation, got %v", err)
	}

	// 5. Returning-user LoginMFA with existing session + PIN only
	mfaResp, err := svc.LoginMFA(ctx, &model.LoginMFARequest{
		SessionID: authResp.SessionID,
		PIN:       "123456",
	})
	if err != nil {
		t.Fatalf("login MFA failed: %v", err)
	}
	if mfaResp.SessionID != authResp.SessionID || mfaResp.AccessToken == "" || !mfaResp.HasPIN || mfaResp.RefreshToken == authResp.RefreshToken {
		t.Fatalf("unexpected MFA response: %+v", mfaResp)
	}
}

func TestUserService_RequestOTP_Errors(t *testing.T) {
	ctx := newTestContext()

	t.Run("nil request and validation errors", func(t *testing.T) {
		svc, _, _, _ := newFullTestService()
		for _, req := range []*model.RequestOTPRequest{
			nil,
			{},
			{Type: entity.IdentifierType_PhoneNumber, Identifier: "+62881115556666", Purpose: "INVALID"},
			{Type: entity.IdentifierType_PhoneNumber, Identifier: "bad-phone"},
			{Type: entity.IdentifierType_Email, Identifier: "bad-email"},
			{Type: entity.IdentifierType("UNKNOWN"), Identifier: "abc"},
		} {
			_, err := svc.RequestOTP(ctx, req)
			if svcErr := common.AsServiceError(err); svcErr == nil || svcErr.HTTPStatus != http.StatusBadRequest {
				t.Fatalf("req=%+v: expected 400, got %v", req, err)
			}
		}
	})

	t.Run("user not found and blocked user", func(t *testing.T) {
		svc, userRepo, _, _ := newFullTestService()

		_, err := svc.RequestOTP(ctx, &model.RequestOTPRequest{
			Type:       entity.IdentifierType_Email,
			Identifier: "missing@digibank.io",
		})
		if svcErr := common.AsServiceError(err); svcErr == nil || svcErr.HTTPStatus != http.StatusNotFound {
			t.Fatalf("expected 404, got %v", err)
		}

		email := "locked@digibank.io"
		userRepo.byEmail[email] = &entity.User{UserID: "u1", Email: &email, Status: entity.UserStatusLocked}
		_, err = svc.RequestOTP(ctx, &model.RequestOTPRequest{
			Type:       entity.IdentifierType_Email,
			Identifier: email,
		})
		if svcErr := common.AsServiceError(err); svcErr == nil || svcErr.HTTPStatus != http.StatusForbidden {
			t.Fatalf("expected 403, got %v", err)
		}
	})

	t.Run("repo and delivery failures return 500", func(t *testing.T) {
		svc, userRepo, otpRepo, _ := newFullTestService()
		email := "ok@digibank.io"
		userRepo.byEmail[email] = &entity.User{UserID: "u1", Email: &email, Status: entity.UserStatusActive}

		userRepo.findErr = errors.New("db down")
		if _, err := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 on user lookup failure")
		}
		userRepo.findErr = nil

		otpRepo.createErr = errors.New("insert failed")
		if _, err := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 on otp create failure")
		}
		otpRepo.createErr = nil

		svc.OTPDelivery = func(_ context.Context, _ string, _ entity.OTPChannel, _ string) error {
			return errors.New("sms gateway timeout")
		}
		if _, err := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 on delivery failure")
		}
	})
}

func TestUserService_VerifyOTP_Errors(t *testing.T) {
	ctx := newTestContext()

	t.Run("validation, not found, expired, wrong code lockout, and email verify", func(t *testing.T) {
		svc, userRepo, otpRepo, _ := newFullTestService()
		var code string
		svc.OTPDelivery = func(_ context.Context, _ string, _ entity.OTPChannel, c string) error {
			code = c
			return nil
		}

		if _, err := svc.VerifyOTP(ctx, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatalf("expected 400 on nil")
		}
		if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: "c1", Code: "12"}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
			t.Fatalf("expected 400 on short code")
		}
		if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: "missing", Code: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
			t.Fatalf("expected 404 on missing challenge")
		}

		email := "user@digibank.io"
		_ = userRepo.Create(ctx, &entity.User{UserID: "u-email", Email: &email, Status: entity.UserStatusPendingVerification})
		otpResp, err := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
		if err != nil {
			t.Fatalf("request OTP: %v", err)
		}

		// 3 wrong codes lock the challenge
		wrongCode := "000000"
		if code == wrongCode {
			wrongCode = "999999"
		}
		for range 3 {
			if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: otpResp.ChallengeID, Code: wrongCode}); common.AsServiceError(err).HTTPStatus != http.StatusUnauthorized {
				t.Fatalf("expected 401 on wrong code")
			}
		}
		if otpRepo.byChallenge[otpResp.ChallengeID].Status != entity.OTPStatusLocked {
			t.Fatalf("expected OTP status LOCKED after 3 failed attempts")
		}
		// Subsequent attempt on locked challenge returns 401
		if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: otpResp.ChallengeID, Code: code}); common.AsServiceError(err).HTTPStatus != http.StatusUnauthorized {
			t.Fatalf("expected 401 on locked challenge")
		}

		// Expired challenge returns 401 and marks EXPIRED
		otpResp2, _ := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
		otpRepo.byChallenge[otpResp2.ChallengeID].ExpiresAt = time.Now().UTC().Add(-1 * time.Minute)
		if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: otpResp2.ChallengeID, Code: code}); common.AsServiceError(err).HTTPStatus != http.StatusUnauthorized {
			t.Fatalf("expected 401 on expired challenge")
		}
		if otpRepo.byChallenge[otpResp2.ChallengeID].Status != entity.OTPStatusExpired {
			t.Fatalf("expected EXPIRED status")
		}

		// Fresh email OTP succeeds and sets EmailVerifiedAt
		otpResp3, _ := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
		if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: otpResp3.ChallengeID, Code: code}); err != nil {
			t.Fatalf("expected email verify to succeed: %v", err)
		}
		if userRepo.byID["u-email"].EmailVerifiedAt == nil {
			t.Fatalf("expected EmailVerifiedAt to be set")
		}
	})

	t.Run("blocked user and repo errors during VerifyOTP", func(t *testing.T) {
		svc, userRepo, otpRepo, sessionRepo := newFullTestService()
		var code string
		svc.OTPDelivery = func(_ context.Context, _ string, _ entity.OTPChannel, c string) error {
			code = c
			return nil
		}
		email := "b@digibank.io"
		_ = userRepo.Create(ctx, &entity.User{UserID: "u-b", Email: &email, Status: entity.UserStatusActive})

		otpResp, _ := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
		userRepo.byID["u-b"].Status = entity.UserStatusSuspended
		if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: otpResp.ChallengeID, Code: code}); common.AsServiceError(err).HTTPStatus != http.StatusForbidden {
			t.Fatalf("expected 403 for suspended user")
		}

		userRepo.byID["u-b"].Status = entity.UserStatusActive
		otpResp2, _ := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
		sessionRepo.createErr = errors.New("session db error")
		if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: otpResp2.ChallengeID, Code: code}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 on session create error")
		}
		sessionRepo.createErr = nil

		otpRepo.findErr = errors.New("otp db error")
		if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: "any", Code: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
			t.Fatalf("expected 500 on otp lookup error")
		}
	})
}

func TestUserService_CreatePIN_And_LoginMFA_Errors(t *testing.T) {
	ctx := newTestContext()
	svc, userRepo, _, sessionRepo := newFullTestService()

	phone := "+62881115556666"
	_ = userRepo.Create(ctx, &entity.User{UserID: "u1", PhoneNumber: &phone, Status: entity.UserStatusActive})
	_ = sessionRepo.Create(ctx, &entity.Session{
		SessionID: "sess-1",
		UserID:    "u1",
		Status:    entity.SessionStatusActive,
		ExpiresAt: time.Now().UTC().Add(1 * time.Hour),
	})

	// CreatePIN error cases
	if _, err := svc.CreatePIN(ctx, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
		t.Fatalf("expected 400 on nil CreatePIN")
	}
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "sess-1", PIN: "abc"}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
		t.Fatalf("expected 400 on non-numeric PIN")
	}
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusUnauthorized {
		t.Fatalf("expected 401 on missing session")
	}
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "unknown-session", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unknown session")
	}

	// LoginMFA before PIN is created -> 400 PIN_NOT_SET
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
		t.Fatalf("expected 400 when PIN not set")
	}
	if _, err := svc.LoginMFA(ctx, nil); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
		t.Fatalf("expected 400 on nil LoginMFA")
	}
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "12"}); common.AsServiceError(err).HTTPStatus != http.StatusBadRequest {
		t.Fatalf("expected 400 on short PIN")
	}

	// Set PIN now
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "sess-1", PIN: "123456"}); err != nil {
		t.Fatalf("create PIN: %v", err)
	}

	// Wrong PIN x2 -> 401, 3rd wrong PIN -> 423 LOCKED, subsequent attempt -> 423 LOCKED
	for i := range 2 {
		if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "000000"}); common.AsServiceError(err).HTTPStatus != http.StatusUnauthorized {
			t.Fatalf("attempt %d: expected 401", i+1)
		}
	}
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "000000"}); common.AsServiceError(err).HTTPStatus != http.StatusLocked {
		t.Fatalf("attempt 3: expected 423 LOCKED")
	}
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusLocked {
		t.Fatalf("expected 423 while locked")
	}

	// Expired session -> 401
	sessionRepo.byID["sess-1"].ExpiresAt = time.Now().UTC().Add(-1 * time.Minute)
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusUnauthorized {
		t.Fatalf("expected 401 on expired session")
	}

	// Blocked user -> 403
	sessionRepo.byID["sess-1"].ExpiresAt = time.Now().UTC().Add(1 * time.Hour)
	userRepo.byID["u1"].PinLockedUntil = nil
	userRepo.byID["u1"].Status = entity.UserStatusClosed
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusForbidden {
		t.Fatalf("expected 403 on closed user")
	}
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusForbidden {
		t.Fatalf("expected 403 on closed user CreatePIN")
	}

	// Repository failure paths for CreatePIN, LoginMFA, and requireActiveSession
	userRepo.byID["u1"].Status = entity.UserStatusActive
	sessionRepo.findErr = errors.New("session db down")
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on session find error")
	}
	sessionRepo.findErr = nil

	userRepo.findErr = errors.New("user db down")
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on user find error in CreatePIN")
	}
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on user find error in LoginMFA")
	}
	userRepo.findErr = nil

	// Session referencing deleted/missing user -> 404
	_ = sessionRepo.Create(ctx, &entity.Session{SessionID: "orphan", UserID: "ghost", Status: entity.SessionStatusActive, ExpiresAt: time.Now().UTC().Add(1 * time.Hour)})
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "orphan", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
		t.Fatalf("expected 404 on orphan session in CreatePIN")
	}
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "orphan", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
		t.Fatalf("expected 404 on orphan session in LoginMFA")
	}

	// Update failures in CreatePIN and LoginMFA
	userRepo.byID["u1"].PinHash = nil
	userRepo.updateErr = errors.New("update failed")
	if _, err := svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on CreatePIN update failure")
	}
	userRepo.updateErr = nil
	_, _ = svc.CreatePIN(ctx, &model.CreatePINRequest{SessionID: "sess-1", PIN: "123456"})

	userRepo.updateErr = errors.New("update failed")
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "000000"}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on failed PIN record update error")
	}
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on success MFA user update error")
	}
	userRepo.updateErr = nil

	sessionRepo.updateErr = errors.New("session update failed")
	if _, err := svc.LoginMFA(ctx, &model.LoginMFARequest{SessionID: "sess-1", PIN: "123456"}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on session update error")
	}
}

func TestUserService_VerifyOTP_UpdateAndUserRepoErrors(t *testing.T) {
	ctx := newTestContext()
	svc, userRepo, otpRepo, _ := newFullTestService()
	var code string
	svc.OTPDelivery = func(_ context.Context, _ string, _ entity.OTPChannel, c string) error {
		code = c
		return nil
	}
	email := "err@digibank.io"
	_ = userRepo.Create(ctx, &entity.User{UserID: "u-err", Email: &email, Status: entity.UserStatusActive})

	// OTP update failure on wrong code & on valid code
	r1, _ := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
	otpRepo.updateErr = errors.New("otp update fail")
	wrong := "000000"
	if code == wrong {
		wrong = "999999"
	}
	if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: r1.ChallengeID, Code: wrong}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on otp attempt update error")
	}
	if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: r1.ChallengeID, Code: code}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on otp verify update error")
	}
	otpRepo.updateErr = nil

	// User lookup failure & user update failure after OTP verify
	r2, _ := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
	userRepo.findErr = errors.New("user lookup fail")
	if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: r2.ChallengeID, Code: code}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on user lookup error")
	}
	userRepo.findErr = nil

	r3, _ := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
	userRepo.updateErr = errors.New("user update fail")
	if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: r3.ChallengeID, Code: code}); common.AsServiceError(err).HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected 500 on user update error")
	}
	userRepo.updateErr = nil

	// Orphan user deleted after OTP created -> 404
	r4, _ := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
	delete(userRepo.byID, "u-err")
	if _, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: r4.ChallengeID, Code: code}); common.AsServiceError(err).HTTPStatus != http.StatusNotFound {
		t.Fatalf("expected 404 on missing user")
	}
}

func TestParseSessionIDFromBearer_Errors(t *testing.T) {
	now := time.Now().UTC()
	if _, err := user.ParseSessionIDFromBearer("bad-token", "secret", now); err == nil {
		t.Fatalf("expected error on malformed token")
	}
	if _, err := user.ParseSessionIDFromBearer("a.b.c", "secret", now); err == nil {
		t.Fatalf("expected error on invalid signature")
	}

	// Expired token generated via VerifyOTP
	ctx := newTestContext()
	svc, userRepo, _, _ := newFullTestService()
	var code string
	svc.OTPDelivery = func(_ context.Context, _ string, _ entity.OTPChannel, c string) error {
		code = c
		return nil
	}
	email := "jwt@digibank.io"
	_ = userRepo.Create(ctx, &entity.User{UserID: "u-jwt", Email: &email, Status: entity.UserStatusActive})
	r, _ := svc.RequestOTP(ctx, &model.RequestOTPRequest{Type: entity.IdentifierType_Email, Identifier: email})
	authResp, err := svc.VerifyOTP(ctx, &model.VerifyOTPRequest{ChallengeID: r.ChallengeID, Code: code})
	if err != nil {
		t.Fatalf("verify otp: %v", err)
	}
	if _, err := user.ParseSessionIDFromBearer(authResp.AccessToken, svc.TokenSecret, now.Add(2*time.Hour)); err == nil {
		t.Fatalf("expected error on expired token")
	}
}
