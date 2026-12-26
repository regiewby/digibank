package config

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/internal/server/config"
	"github.com/regiewby/digibank/identity-service/internal/server/middleware"
)

const ginLogTag = "config.gin"

func NewGinEngine(appCfg *config.AppConfig) *gin.Engine {
	if appCfg != nil && (appCfg.Env == "production" || appCfg.Env == "prod") {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	engine := gin.New()
	engine.Use(middleware.RequestTrace())
	engine.Use(RecoveryMiddleware())
	engine.Use(LoggingMiddleware())

	engine.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID", "X-Trace-ID", "X-SERVICE-ID", "X-SESSION-ID", "X-Idempotency-Key"},
		ExposeHeaders:    []string{"Content-Length", "X-Request-ID", "X-Trace-ID"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	serviceName := "identity-service"
	if appCfg != nil && appCfg.ServiceName != "" {
		serviceName = appCfg.ServiceName
	}

	engine.GET("/health", HealthCheckHandler(serviceName))
	engine.GET("/ping", PingHandler())

	slog.Default().Info(ginLogTag, "Gin engine initialized successfully")
	return engine
}

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		c.Next()

		latency := time.Since(startTime)
		statusCode := c.Writer.Status()

		slog.FromContext(c.Request.Context()).Info("http.request", "HTTP request",
			slog.Int(slog.TagHTTPStatus, statusCode),
			slog.String(slog.TagHTTPMethod, c.Request.Method),
			slog.String(slog.TagHTTPPath, c.Request.URL.Path),
			slog.String("query", c.Request.URL.RawQuery),
			slog.String(slog.TagClientIP, c.ClientIP()),
			slog.String("user_agent", c.Request.UserAgent()),
			slog.Int64(slog.TagLatencyMs, latency.Milliseconds()),
			slog.String(slog.TagError, c.Errors.ByType(gin.ErrorTypePrivate).String()),
		)
	}
}

func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				slog.FromContext(c.Request.Context()).Error("http.recovery", "Panic recovered",
					slog.Any(slog.TagError, err),
					slog.String(slog.TagHTTPMethod, c.Request.Method),
					slog.String(slog.TagHTTPPath, c.Request.URL.Path),
					slog.String(slog.TagClientIP, c.ClientIP()),
				)

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "Internal server error",
				})
			}
		}()
		c.Next()
	}
}

func HealthCheckHandler(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": serviceName,
			"time":    time.Now().Format(time.RFC3339),
		})
	}
}

func PingHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	}
}
