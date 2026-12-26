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

// BindDevice binds and trusts a device for a user who has already verified their
// identifier via OTP (active session required).
func (s *UserServiceImpl) BindDevice(ctx context.Context, req *model.BindDeviceRequest) (*model.BindDeviceResponse, error) {
	if req == nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
	}

	req.SessionID = strings.TrimSpace(req.SessionID)
	req.DeviceID = strings.TrimSpace(req.DeviceID)
	req.DeviceName = strings.TrimSpace(req.DeviceName)
	req.DeviceType = entity.DeviceType(strings.ToUpper(strings.TrimSpace(string(req.DeviceType))))
	req.OSVersion = strings.TrimSpace(req.OSVersion)
	req.AppVersion = strings.TrimSpace(req.AppVersion)
	req.PushToken = strings.TrimSpace(req.PushToken)

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}
	if !req.DeviceType.IsValid() {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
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
		slog.FromContext(ctx).Error(logTag, "failed to lookup user for device binding", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if isUserBlocked(foundUser.Status) {
		return nil, common.NewServiceError(common.ErrCode_Forbidden, nil)
	}

	if foundUser.PhoneVerifiedAt == nil && foundUser.EmailVerifiedAt == nil {
		return nil, common.NewServiceError(common.ErrCode_Forbidden, []common.ErrorDetail{
			{
				ErrorCode: "OTP_NOT_VERIFIED",
				Message:   "identifier must be verified by OTP before binding a device",
			},
		})
	}

	now := s.now()
	existing, err := s.DeviceRepository.FindByUserAndDeviceID(ctx, foundUser.UserID, req.DeviceID)
	if err != nil && !errors.Is(err, data.ErrRecordNotFound) {
		slog.FromContext(ctx).Error(logTag, "failed to lookup device", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	if existing != nil {
		existing.DeviceName = optionalStringPtr(req.DeviceName)
		existing.DeviceType = req.DeviceType
		existing.OSVersion = optionalStringPtr(req.OSVersion)
		existing.AppVersion = optionalStringPtr(req.AppVersion)
		existing.PushToken = optionalStringPtr(req.PushToken)
		existing.IsTrusted = true
		existing.TrustedAt = &now
		existing.LastSeenAt = &now
		existing.RevokedAt = nil

		if err := s.DeviceRepository.Update(ctx, existing); err != nil {
			slog.FromContext(ctx).Error(logTag, "failed to update bound device", slog.Err(err))
			return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
		}
	} else {
		device := &entity.UserDevice{
			DeviceID:   req.DeviceID,
			UserID:     foundUser.UserID,
			DeviceName: optionalStringPtr(req.DeviceName),
			DeviceType: req.DeviceType,
			OSVersion:  optionalStringPtr(req.OSVersion),
			AppVersion: optionalStringPtr(req.AppVersion),
			PushToken:  optionalStringPtr(req.PushToken),
			IsTrusted:  true,
			TrustedAt:  &now,
			LastSeenAt: &now,
		}
		if err := s.DeviceRepository.Create(ctx, device); err != nil {
			slog.FromContext(ctx).Error(logTag, "failed to create bound device", slog.Err(err))
			return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
		}
	}

	slog.FromContext(ctx).Info(logTag, "device bound and trusted",
		slog.String(slog.TagUserID, foundUser.UserID),
		slog.String(slog.TagDeviceID, req.DeviceID),
		slog.String("device_type", string(req.DeviceType)),
	)

	return &model.BindDeviceResponse{
		DeviceID:   req.DeviceID,
		DeviceName: req.DeviceName,
		DeviceType: req.DeviceType,
		IsTrusted:  true,
	}, nil
}

func optionalStringPtr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
