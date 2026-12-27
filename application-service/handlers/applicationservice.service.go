package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/application-service/internal/service"
	"github.com/regiewby/digibank/common/slog"
)

const (
	logTag           = "handlers"
	headerServiceID  = "X-SERVICE-ID"
	allowedServiceID = "DIGIBANK"
)

type ApplicationService struct {
	Validator          *validator.Validate
	ApplicationService service.IApplicationService
}

func NewApplicationService(v *validator.Validate, appService service.IApplicationService) *ApplicationService {
	if v == nil {
		v = validator.New()
	}
	return &ApplicationService{
		Validator:          v,
		ApplicationService: appService,
	}
}

func (s *ApplicationService) validateServiceIDHeader(ctx *gin.Context) error {
	serviceID := ctx.GetHeader(headerServiceID)
	if serviceID != allowedServiceID {
		slog.FromContext(ctx.Request.Context()).Warn(logTag, "invalid header value X-SERVICE-ID", slog.String(slog.TagServiceID, serviceID))
		return common.NewServiceError(common.ErrCode_BadRequest, nil)
	}
	return nil
}

func (s *ApplicationService) parseApplicationIDParam(ctx *gin.Context) (string, error) {
	id := strings.TrimSpace(ctx.Param("id"))
	if err := s.Validator.Var(id, "required,uuid"); err != nil {
		return "", common.NewServiceError(common.ErrCode_BadRequest, []common.ErrorDetail{
			{
				ErrorCode: "VALIDATION_ERROR",
				Message:   "path parameter 'id' must be a valid UUID",
				Path:      "id",
			},
		})
	}
	return id, nil
}

func writeHandlerError(ctx *gin.Context, action string, err error) {
	reqCtx := ctx.Request.Context()
	if svcErr := common.AsServiceError(err); svcErr != nil {
		if svcErr.HTTPStatus >= http.StatusInternalServerError {
			slog.FromContext(reqCtx).Error(logTag, action+" service error", slog.Err(err))
		} else {
			slog.FromContext(reqCtx).Warn(logTag, action+" rejected", slog.String(slog.TagErrorCode, svcErr.Code))
		}
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	slog.FromContext(reqCtx).Error(logTag, action+" unexpected error", slog.Err(err))
	svcErr := common.NewServiceError(common.ErrCode_InternalServerError, nil)
	ctx.JSON(svcErr.HTTPStatus, svcErr)
}
