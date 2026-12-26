package handlers

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/internal/common"
	"github.com/regiewby/digibank/identity-service/internal/service"
	"github.com/regiewby/digibank/identity-service/internal/service/user"
)

const (
	logTag                  = "handlers"
	headerServiceID         = "X-SERVICE-ID"
	headerSessionID         = "X-SESSION-ID"
	expectedServiceID       = "DIGIBANK"
	defaultDevHandlerSecret = "digibank-identity-dev-secret-change-in-prod"
)

type IdentityService struct {
	Validator   *validator.Validate
	UserService service.IAuthService
	TokenSecret string
}

func NewIdentityService(v *validator.Validate, userService service.IAuthService) *IdentityService {
	if v == nil {
		v = validator.New()
	}
	secret := os.Getenv("IDENTITY_TOKEN_SECRET")
	if secret == "" {
		secret = defaultDevHandlerSecret
	}
	return &IdentityService{
		Validator:   v,
		UserService: userService,
		TokenSecret: secret,
	}
}

func (s *IdentityService) validateServiceHeader(ctx *gin.Context) error {
	serviceID := ctx.GetHeader(headerServiceID)
	if serviceID != expectedServiceID {
		slog.FromContext(ctx.Request.Context()).Warn(logTag, "invalid header value X-SERVICE-ID", slog.String(slog.TagServiceID, serviceID))
		return common.NewServiceError(common.ErrCode_BadRequest, nil)
	}
	return nil
}

func (s *IdentityService) resolveSessionID(ctx *gin.Context, bodySessionID string) string {
	if sid := strings.TrimSpace(bodySessionID); sid != "" {
		return sid
	}
	if sid := strings.TrimSpace(ctx.GetHeader(headerSessionID)); sid != "" {
		return sid
	}
	authHeader := strings.TrimSpace(ctx.GetHeader("Authorization"))
	if strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if sid, err := user.ParseSessionIDFromBearer(token, s.TokenSecret, time.Now().UTC()); err == nil {
			return sid
		}
	}
	return ""
}

func (s *IdentityService) writeError(ctx *gin.Context, op string, err error) {
	reqCtx := ctx.Request.Context()
	if svcErr := common.AsServiceError(err); svcErr != nil {
		if svcErr.HTTPStatus >= http.StatusInternalServerError {
			slog.FromContext(reqCtx).Error(logTag, op+" service error", slog.Err(err))
		} else {
			slog.FromContext(reqCtx).Warn(logTag, op+" rejected", slog.String(slog.TagErrorCode, svcErr.Code))
		}
		ctx.JSON(svcErr.HTTPStatus, svcErr)
		return
	}

	slog.FromContext(reqCtx).Error(logTag, op+" unexpected error", slog.Err(err))
	svcErr := common.NewServiceError(common.ErrCode_InternalServerError, nil)
	ctx.JSON(svcErr.HTTPStatus, svcErr)
}
