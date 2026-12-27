package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/model"
)

func (s *IdentityService) BindDevice(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	if err := s.validateServiceHeader(ctx); err != nil {
		s.writeError(ctx, "BindDevice", err)
		return
	}

	var req model.BindDeviceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(reqCtx).Warn(logTag, "BindDevice ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	if err := s.Validator.Struct(&req); err != nil {
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}
	if !entity.DeviceType.IsValid(req.DeviceType) {
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	req.SessionID = s.resolveSessionID(ctx, req.SessionID)
	resp, err := s.UserService.BindDevice(reqCtx, &req)
	if err != nil {
		s.writeError(ctx, "BindDevice", err)
		return
	}

	ctx.JSON(http.StatusCreated, resp)
}
