package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/model"
)

func (s *IdentityService) Signup(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	var req model.SignupRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(reqCtx).Warn(logTag, "Signup ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	if err := s.validateSignupRequest(ctx, &req); err != nil {
		slog.FromContext(reqCtx).Warn(logTag, "Signup validateSignupRequest error", slog.Err(err))
		if svcErr := common.AsServiceError(err); svcErr != nil {
			ctx.JSON(svcErr.HTTPStatus, svcErr)
			return
		}
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	resp, err := s.UserService.Create(reqCtx, &req)
	if err != nil {
		if svcErr := common.AsServiceError(err); svcErr != nil {
			if svcErr.HTTPStatus >= http.StatusInternalServerError {
				slog.FromContext(reqCtx).Error(logTag, "Signup service error", slog.Err(err))
			} else {
				slog.FromContext(reqCtx).Warn(logTag, "Signup rejected", slog.String(slog.TagErrorCode, svcErr.Code))
			}
			ctx.JSON(svcErr.HTTPStatus, svcErr)
			return
		}

		slog.FromContext(reqCtx).Error(logTag, "Signup unexpected error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_InternalServerError, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	ctx.JSON(http.StatusCreated, resp)
}

func (s *IdentityService) validateSignupRequest(ctx *gin.Context, req *model.SignupRequest) error {
	reqCtx := ctx.Request.Context()

	if err := s.Validator.Struct(req); err != nil {
		return common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
	}

	if !entity.IdentifierType.IsValid(req.Type) {
		slog.FromContext(reqCtx).Warn(logTag, "invalid identifier type", slog.String("type", string(req.Type)))
		return common.NewServiceError(common.ErrCode_BadRequest, nil)
	}

	serviceID := ctx.GetHeader("X-SERVICE-ID")
	if serviceID != "DIGIBANK" {
		slog.FromContext(reqCtx).Warn(logTag, "invalid header value X-SERVICE-ID", slog.String(slog.TagServiceID, serviceID))
		return common.NewServiceError(common.ErrCode_BadRequest, nil)
	}

	return nil
}
