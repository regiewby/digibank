package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/application-service/internal/model"
	"github.com/regiewby/digibank/common/slog"
)

func (s *ApplicationService) CreateApplication(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()

	var req model.CreateApplicationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(reqCtx).Warn(logTag, "CreateApplication ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	if err := s.validateServiceIDHeader(ctx); err != nil {
		writeHandlerError(ctx, "CreateApplication", err)
		return
	}

	if err := s.Validator.Struct(&req); err != nil {
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, common.ParseValidationErrors(err))
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	resp, err := s.ApplicationService.Create(reqCtx, &req)
	if err != nil {
		writeHandlerError(ctx, "CreateApplication", err)
		return
	}

	ctx.JSON(http.StatusCreated, resp)
}
