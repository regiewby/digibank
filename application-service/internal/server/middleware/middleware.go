package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/regiewby/digibank/application-service/internal/common"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/common/trace"
)

const (
	HeaderServiceID     = "X-SERVICE-ID"
	ContextKeyServiceID = "service_id"
)

func RequestTrace() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = trace.FromHTTPRequest(c.Request, c.Writer)
		c.Next()
	}
}

func RequireServiceID() gin.HandlerFunc {
	return func(c *gin.Context) {
		serviceID := strings.TrimSpace(c.GetHeader(HeaderServiceID))
		if serviceID == "" {
			svcErr := common.NewServiceError(common.ErrCode_BadRequest, []common.ErrorDetail{
				{
					ErrorCode: "MISSING_HEADER",
					Message:   "X-SERVICE-ID header is required",
					Path:      HeaderServiceID,
				},
			})
			c.AbortWithStatusJSON(svcErr.HTTPStatus, svcErr)
			return
		}

		c.Set(ContextKeyServiceID, serviceID)
		ctx := slog.WithFields(c.Request.Context(), slog.TagServiceID, serviceID)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
