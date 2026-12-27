package user

import (
	"context"
	"errors"
	"strings"

	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/model"
)

func (s *UserServiceImpl) CreatePIN(ctx context.Context, req *model.CreatePINRequest) (*model.GenericResponse, error) {
	if req == nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
	}

	req.SessionID = strings.TrimSpace(req.SessionID)
	req.PIN = strings.TrimSpace(req.PIN)

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}

	session, err := s.requireActiveSession(ctx, req.SessionID)
	if err != nil {
		return nil, err
	}

	foundUser, err := s.UserRepository.FindByUserID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to lookup user for PIN creation", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if isUserBlocked(foundUser.Status) {
		return nil, common.NewServiceError(common.ErrCode_Forbidden, nil)
	}

	if foundUser.PinHash != nil && *foundUser.PinHash != "" {
		return nil, common.NewServiceError(common.ErrCode_Conflict, nil)
	}

	hashedPIN, err := hashPIN(req.PIN)
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to hash PIN", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	now := s.now()
	zero := uint32(0)
	foundUser.PinHash = &hashedPIN
	foundUser.PinChangedAt = &now
	foundUser.PinUpdatedAt = &now
	foundUser.FailedPinAttempts = 0
	foundUser.PinFailedAttempts = &zero
	foundUser.PinLockedUntil = nil

	if err := s.UserRepository.Update(ctx, foundUser); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to save user PIN", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	slog.FromContext(ctx).Info(logTag, "user PIN created", slog.String(slog.TagUserID, foundUser.UserID))

	return &model.GenericResponse{Success: true}, nil
}

// LoginMFA authenticates a returning user who already has an active session using only their 6-digit PIN.
func (s *UserServiceImpl) LoginMFA(ctx context.Context, req *model.LoginMFARequest) (*model.AuthSessionResponse, error) {
	if req == nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
	}

	req.SessionID = strings.TrimSpace(req.SessionID)
	req.PIN = strings.TrimSpace(req.PIN)

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}

	session, err := s.requireActiveSession(ctx, req.SessionID)
	if err != nil {
		return nil, err
	}

	foundUser, err := s.UserRepository.FindByUserID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to lookup user for MFA login", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if isUserBlocked(foundUser.Status) {
		return nil, common.NewServiceError(common.ErrCode_Forbidden, nil)
	}

	if foundUser.PinHash == nil || *foundUser.PinHash == "" {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, []common.ErrorDetail{
			{
				ErrorCode: "PIN_NOT_SET",
				Message:   "user has not created a PIN yet",
			},
		})
	}

	now := s.now()
	if foundUser.PinLockedUntil != nil && now.Before(*foundUser.PinLockedUntil) {
		return nil, common.NewServiceError(common.ErrCode_Locked, nil)
	}

	if !verifyPIN(req.PIN, *foundUser.PinHash) {
		attempts := foundUser.FailedPinAttempts + 1
		foundUser.FailedPinAttempts = attempts
		foundUser.PinFailedAttempts = &attempts

		errCode := common.ErrCode_Unauthorized
		if attempts >= defaultMaxPINAttempts {
			lockedUntil := now.Add(defaultPINLockDuration)
			foundUser.PinLockedUntil = &lockedUntil
			errCode = common.ErrCode_Locked
		}

		if updateErr := s.UserRepository.Update(ctx, foundUser); updateErr != nil {
			slog.FromContext(ctx).Error(logTag, "failed to record failed PIN attempt", slog.Err(updateErr))
			return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
		}

		return nil, common.NewServiceError(errCode, nil)
	}

	zero := uint32(0)
	foundUser.FailedPinAttempts = 0
	foundUser.PinFailedAttempts = &zero
	foundUser.PinLockedUntil = nil
	foundUser.LastLoginAt = &now

	if err := s.UserRepository.Update(ctx, foundUser); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to update user after MFA login", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	refreshToken, err := generateRandomToken(32)
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to rotate refresh token", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	session.RefreshTokenHash = hashSHA256(refreshToken)
	session.LastActiveAt = &now
	if err := s.SessionRepository.Update(ctx, session); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to update session on MFA login", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	accessToken, err := generateAccessToken(foundUser.UserID, session.SessionID, s.TokenSecret, now, defaultAccessTokenTTL)
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to generate access token", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	slog.FromContext(ctx).Info(logTag, "MFA PIN login succeeded",
		slog.String(slog.TagUserID, foundUser.UserID),
		slog.String(slog.TagSessionID, session.SessionID),
	)

	return &model.AuthSessionResponse{
		SessionID:    session.SessionID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(defaultAccessTokenTTL.Seconds()),
		HasPIN:       true,
	}, nil
}

func (s *UserServiceImpl) requireActiveSession(ctx context.Context, sessionID string) (*entity.Session, error) {
	if sessionID == "" {
		return nil, common.NewServiceError(common.ErrCode_Unauthorized, nil)
	}

	session, err := s.SessionRepository.FindBySessionID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_Unauthorized, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to lookup session", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	now := s.now()
	if session.Status != entity.SessionStatusActive || now.After(session.ExpiresAt) {
		return nil, common.NewServiceError(common.ErrCode_Unauthorized, nil)
	}

	return session, nil
}
