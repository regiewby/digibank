package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/model"
)

func (s *IdentityService) RequestOTP(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	if err := s.validateServiceHeader(ctx); err != nil {
		s.writeError(ctx, "RequestOTP", err)
		return
	}

	var req model.RequestOTPRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(reqCtx).Warn(logTag, "RequestOTP ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	if err := s.Validator.Struct(&req); err != nil {
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}
	if !entity.IdentifierType.IsValid(req.Type) {
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	resp, err := s.UserService.RequestOTP(reqCtx, &req)
	if err != nil {
		s.writeError(ctx, "RequestOTP", err)
		return
	}

	ctx.JSON(http.StatusCreated, resp)
}

func (s *IdentityService) VerifyOTP(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	if err := s.validateServiceHeader(ctx); err != nil {
		s.writeError(ctx, "VerifyOTP", err)
		return
	}

	var req model.VerifyOTPRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(reqCtx).Warn(logTag, "VerifyOTP ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	if err := s.Validator.Struct(&req); err != nil {
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	resp, err := s.UserService.VerifyOTP(reqCtx, &req)
	if err != nil {
		s.writeError(ctx, "VerifyOTP", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}
