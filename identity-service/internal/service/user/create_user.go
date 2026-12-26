package user

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/regiewby/digibank/common/data"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/model"
)

var e164PhoneRegex = regexp.MustCompile(`^\+62[0-9]{8,13}$`)

func (s *UserServiceImpl) Create(ctx context.Context, req *model.SignupRequest) (*model.GenericResponse, error) {
	if req == nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, []common.ErrorDetail{
			{
				ErrorCode: "VALIDATION_ERROR",
				Message:   "request body is required",
			},
		})
	}

	req.Type = entity.IdentifierType(strings.ToUpper(strings.TrimSpace(string(req.Type))))
	req.Identifier = strings.TrimSpace(req.Identifier)

	if err := s.Validator.Struct(req); err != nil {
		return nil, common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}

	newUser := &entity.User{
		IdentifierType: req.Type,
		Status:         entity.UserStatusPendingVerification,
	}

	switch req.Type {
	case entity.IdentifierType_PhoneNumber:
		if !e164PhoneRegex.MatchString(req.Identifier) {
			return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
		}

		existing, err := s.UserRepository.FindByPhoneNumber(ctx, req.Identifier)
		if err != nil && !errors.Is(err, data.ErrRecordNotFound) {
			slog.FromContext(ctx).Error(logTag, "failed to lookup user by phone number", slog.Err(err))
			return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
		}
		if existing != nil {
			return nil, common.NewServiceError(common.ErrCode_Conflict, nil)
		}

		phone := req.Identifier
		newUser.PhoneNumber = &phone

	case entity.IdentifierType_Email:
		email := strings.ToLower(req.Identifier)
		if err := s.Validator.Var(email, "email"); err != nil {
			return nil, common.NewServiceError(common.ErrCode_BadRequest, nil)
		}

		existing, err := s.UserRepository.FindByEmail(ctx, email)
		if err != nil && !errors.Is(err, data.ErrRecordNotFound) {
			slog.FromContext(ctx).Error(logTag, fmt.Sprintf("failed to lookup user by email: %s", err))
			return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
		}
		if existing != nil {
			return nil, common.NewServiceError(common.ErrCode_Conflict, nil)
		}

		newUser.Email = &email

	default:
		return nil, common.NewServiceError(common.ErrCode_Forbidden, nil)
	}

	userID, err := generateUserID()
	if err != nil {
		slog.FromContext(ctx).Error(logTag, "failed to generate user id", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}
	newUser.UserID = userID

	if err := s.UserRepository.Create(ctx, newUser); err != nil {
		if errors.Is(err, data.ErrDuplicateEntry) {
			return nil, common.NewServiceError(common.ErrCode_Conflict, nil)
		}
		slog.FromContext(ctx).Error(logTag, "failed to create user", slog.Err(err))
		return nil, common.NewServiceError(common.ErrCode_InternalServerError, nil)
	}

	slog.FromContext(ctx).Info(logTag, "user created",
		slog.String(slog.TagUserID, newUser.UserID),
		slog.String("identifier_type", string(req.Type)),
	)

	return &model.GenericResponse{
		Success: true,
	}, nil
}

func generateUserID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	// Set UUID version 4 and RFC 4122 variant bits.
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16],
	), nil
}
