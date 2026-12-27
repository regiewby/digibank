package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/application-service/internal/model"
	"github.com/regiewby/digibank/common/slog"
)

func (s *ApplicationService) GetApplication(ctx *gin.Context) {
	if err := s.validateServiceIDHeader(ctx); err != nil {
		writeHandlerError(ctx, "GetApplication", err)
		return
	}

	appID, err := s.parseApplicationIDParam(ctx)
	if err != nil {
		writeHandlerError(ctx, "GetApplication", err)
		return
	}

	resp, err := s.ApplicationService.GetByID(ctx.Request.Context(), appID)
	if err != nil {
		writeHandlerError(ctx, "GetApplication", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (s *ApplicationService) GetCurrentApplication(ctx *gin.Context) {
	if err := s.validateServiceIDHeader(ctx); err != nil {
		writeHandlerError(ctx, "GetCurrentApplication", err)
		return
	}

	userID := ctx.Query("user_id")
	resp, err := s.ApplicationService.GetCurrentByUserID(ctx.Request.Context(), userID)
	if err != nil {
		writeHandlerError(ctx, "GetCurrentApplication", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (s *ApplicationService) UpsertApplicant(ctx *gin.Context) {
	if err := s.validateServiceIDHeader(ctx); err != nil {
		writeHandlerError(ctx, "UpsertApplicant", err)
		return
	}

	appID, err := s.parseApplicationIDParam(ctx)
	if err != nil {
		writeHandlerError(ctx, "UpsertApplicant", err)
		return
	}

	var req model.UpsertApplicantRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(ctx.Request.Context()).Warn(logTag, "UpsertApplicant ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	resp, err := s.ApplicationService.UpsertApplicant(ctx.Request.Context(), appID, &req)
	if err != nil {
		writeHandlerError(ctx, "UpsertApplicant", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (s *ApplicationService) UpsertAddresses(ctx *gin.Context) {
	if err := s.validateServiceIDHeader(ctx); err != nil {
		writeHandlerError(ctx, "UpsertAddresses", err)
		return
	}

	appID, err := s.parseApplicationIDParam(ctx)
	if err != nil {
		writeHandlerError(ctx, "UpsertAddresses", err)
		return
	}

	var req model.UpsertAddressesRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(ctx.Request.Context()).Warn(logTag, "UpsertAddresses ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	resp, err := s.ApplicationService.UpsertAddresses(ctx.Request.Context(), appID, &req)
	if err != nil {
		writeHandlerError(ctx, "UpsertAddresses", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (s *ApplicationService) UpsertFinancialProfile(ctx *gin.Context) {
	if err := s.validateServiceIDHeader(ctx); err != nil {
		writeHandlerError(ctx, "UpsertFinancialProfile", err)
		return
	}

	appID, err := s.parseApplicationIDParam(ctx)
	if err != nil {
		writeHandlerError(ctx, "UpsertFinancialProfile", err)
		return
	}

	var req model.UpsertFinancialProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(ctx.Request.Context()).Warn(logTag, "UpsertFinancialProfile ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	resp, err := s.ApplicationService.UpsertFinancialProfile(ctx.Request.Context(), appID, &req)
	if err != nil {
		writeHandlerError(ctx, "UpsertFinancialProfile", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (s *ApplicationService) UpsertBeneficialOwners(ctx *gin.Context) {
	if err := s.validateServiceIDHeader(ctx); err != nil {
		writeHandlerError(ctx, "UpsertBeneficialOwners", err)
		return
	}

	appID, err := s.parseApplicationIDParam(ctx)
	if err != nil {
		writeHandlerError(ctx, "UpsertBeneficialOwners", err)
		return
	}

	var req model.UpsertBeneficialOwnersRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(ctx.Request.Context()).Warn(logTag, "UpsertBeneficialOwners ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	resp, err := s.ApplicationService.UpsertBeneficialOwners(ctx.Request.Context(), appID, &req)
	if err != nil {
		writeHandlerError(ctx, "UpsertBeneficialOwners", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (s *ApplicationService) CreateKYCCheck(ctx *gin.Context) {
	if err := s.validateServiceIDHeader(ctx); err != nil {
		writeHandlerError(ctx, "CreateKYCCheck", err)
		return
	}

	appID, err := s.parseApplicationIDParam(ctx)
	if err != nil {
		writeHandlerError(ctx, "CreateKYCCheck", err)
		return
	}

	var req model.CreateKYCCheckRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		slog.FromContext(ctx.Request.Context()).Warn(logTag, "CreateKYCCheck ShouldBindJSON error", slog.Err(err))
		svcErr := common.NewServiceError(common.ErrCode_BadRequest, nil)
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	resp, err := s.ApplicationService.CreateKYCCheck(ctx.Request.Context(), appID, &req)
	if err != nil {
		writeHandlerError(ctx, "CreateKYCCheck", err)
		return
	}

	ctx.JSON(http.StatusCreated, resp)
}

func (s *ApplicationService) SubmitApplication(ctx *gin.Context) {
	if err := s.validateServiceIDHeader(ctx); err != nil {
		writeHandlerError(ctx, "SubmitApplication", err)
		return
	}

	appID, err := s.parseApplicationIDParam(ctx)
	if err != nil {
		writeHandlerError(ctx, "SubmitApplication", err)
		return
	}

	resp, err := s.ApplicationService.Submit(ctx.Request.Context(), appID)
	if err != nil {
		writeHandlerError(ctx, "SubmitApplication", err)
		return
	}

	ctx.JSON(http.StatusOK, resp)
}
