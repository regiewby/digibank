package user

import (
	"context"
	"crypto/subtle"
	"errors"
	"strings"

	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/model"
)

func (s *UserServiceImpl) RequestOTP(ctx context.Context, req *model.RequestOTPRequest) (*model.RequestOTPResponse, error) {
	if req == nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
	}

	req.Type = entity.IdentifierType(strings.ToUpper(strings.TrimSpace(string(req.Type))))
	req.Identifier = strings.TrimSpace(req.Identifier)
	req.Purpose = entity.OTPPurpose(strings.ToUpper(strings.TrimSpace(string(req.Purpose))))
	if req.Purpose == "" {
		req.Purpose = entity.OTPPurposeLogin
	}

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}
	if !req.Purpose.IsValid() {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
	}

	var (
		foundUser *entity.User
		channel   entity.OTPChannel
		target    string
		err       error
	)

	switch req.Type {
	case entity.IdentifierType_PhoneNumber:
		if !e164PhoneRegex.MatchString(req.Identifier) {
			return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
		}
		target = req.Identifier
		channel = entity.OTPChannelSMS
		foundUser, err = s.UserRepository.FindByPhoneNumber(ctx, target)
	case entity.IdentifierType_Email:
		target = strings.ToLower(req.Identifier)
		if valErr := s.Validator.Var(target, "email"); valErr != nil {
			return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
		}
		channel = entity.OTPChannelEmail
		foundUser, err = s.UserRepository.FindByEmail(ctx, target)
	default:
		return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
	}

	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to lookup user for OTP request", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if isUserBlocked(foundUser.Status) {
		return nil, common.NewServiceError(common.ErrCode_Forbidden, nil)
	}

	challengeID, err := generateUserID()
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to generate challenge id", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	code, err := generateOTPCode()
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to generate OTP code", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	now := s.now()
	otp := &entity.OTPVerification{
		ChallengeID: challengeID,
		UserID:      foundUser.UserID,
		Target:      target,
		Channel:     channel,
		Purpose:     req.Purpose,
		CodeHash:    hashSHA256(code),
		Attempts:    0,
		MaxAttempts: defaultOTPMaxAttempts,
		Status:      entity.OTPStatusPending,
		ExpiresAt:   now.Add(defaultOTPTTL),
	}

	if err := s.OTPRepository.Create(ctx, otp); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to persist OTP challenge", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if s.OTPDelivery != nil {
		if err := s.OTPDelivery(ctx, target, channel, code); err != nil {
			slog.FromContext(ctx).Error(logTag, "failed to deliver OTP", slog.Err(err))
			return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
		}
	}

	slog.FromContext(ctx).Info(logTag, "OTP challenge created",
		slog.String(slog.TagUserID, foundUser.UserID),
		slog.String("challenge_id", challengeID),
		slog.String("channel", string(channel)),
		slog.String("purpose", string(req.Purpose)),
	)

	return &model.RequestOTPResponse{
		ChallengeID: challengeID,
		ExpiresIn:   int64(defaultOTPTTL.Seconds()),
	}, nil
}

func (s *UserServiceImpl) VerifyOTP(ctx context.Context, req *model.VerifyOTPRequest) (*model.AuthSessionResponse, error) {
	if req == nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
	}

	req.ChallengeID = strings.TrimSpace(req.ChallengeID)
	req.Code = strings.TrimSpace(req.Code)

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}

	otp, err := s.OTPRepository.FindByChallengeID(ctx, req.ChallengeID)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to lookup OTP challenge", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if otp.Status != entity.OTPStatusPending {
		return nil, common.NewServiceError(common.ErrCode_Unauthorized, nil)
	}

	now := s.now()
	if now.After(otp.ExpiresAt) {
		otp.Status = entity.OTPStatusExpired
		_ = s.OTPRepository.Update(ctx, otp)
		return nil, common.NewServiceError(common.ErrCode_Unauthorized, nil)
	}

	submittedHash := hashSHA256(req.Code)
	if subtle.ConstantTimeCompare([]byte(submittedHash), []byte(otp.CodeHash)) != 1 {
		otp.Attempts++
		if otp.Attempts >= otp.MaxAttempts {
			otp.Status = entity.OTPStatusLocked
		}
		if updateErr := s.OTPRepository.Update(ctx, otp); updateErr != nil {
			slog.FromContext(ctx).Error(logTag, "failed to update OTP attempt count", slog.Err(updateErr))
			return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
		}
		return nil, common.NewServiceError(common.ErrCode_Unauthorized, nil)
	}

	otp.Status = entity.OTPStatusVerified
	otp.VerifiedAt = &now
	if err := s.OTPRepository.Update(ctx, otp); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to mark OTP verified", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	foundUser, err := s.UserRepository.FindByUserID(ctx, otp.UserID)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			return nil, common.NewServiceError(common.ErrCode_ResourceNotFound, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to lookup user after OTP verify", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if isUserBlocked(foundUser.Status) {
		return nil, common.NewServiceError(common.ErrCode_Forbidden, nil)
	}

	if otp.Channel == entity.OTPChannelSMS && foundUser.PhoneVerifiedAt == nil {
		foundUser.PhoneVerifiedAt = &now
	}
	if otp.Channel == entity.OTPChannelEmail && foundUser.EmailVerifiedAt == nil {
		foundUser.EmailVerifiedAt = &now
	}
	if foundUser.Status == entity.UserStatusPendingVerification {
		foundUser.Status = entity.UserStatusActive
	}
	foundUser.LastLoginAt = &now

	if err := s.UserRepository.Update(ctx, foundUser); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to update verified user", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	sessionID, err := generateUserID()
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to generate session id", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	refreshToken, err := generateRandomToken(32)
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to generate refresh token", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	session := &entity.Session{
		SessionID:        sessionID,
		UserID:           foundUser.UserID,
		RefreshTokenHash: hashSHA256(refreshToken),
		Status:           entity.SessionStatusActive,
		LastActiveAt:     &now,
		ExpiresAt:        now.Add(defaultSessionTTL),
	}
	if err := s.SessionRepository.Create(ctx, session); err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to create session", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	accessToken, err := generateAccessToken(foundUser.UserID, sessionID, s.TokenSecret, now, defaultAccessTokenTTL)
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to generate access token", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	slog.FromContext(ctx).Info(logTag, "OTP verified and session created",
		slog.String(slog.TagUserID, foundUser.UserID),
		slog.String(slog.TagSessionID, sessionID),
	)

	return &model.AuthSessionResponse{
		SessionID:    sessionID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(defaultAccessTokenTTL.Seconds()),
		HasPIN:       foundUser.PinHash != nil && *foundUser.PinHash != "",
	}, nil
}

func isUserBlocked(status entity.UserStatus) bool {
	return status == entity.UserStatusLocked ||
		status == entity.UserStatusSuspended ||
		status == entity.UserStatusClosed
}
