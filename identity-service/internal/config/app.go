package config

import (
	"context"

	"github.com/IBM/sarama"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/handlers"
	"github.com/regiewby/digibank/identity-service/internal/entity"
	"github.com/regiewby/digibank/identity-service/internal/repository/db"
	"github.com/regiewby/digibank/identity-service/internal/server/config"
	"github.com/regiewby/digibank/identity-service/internal/service/user"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB        *gorm.DB
	App       *gin.Engine
	Validate  *validator.Validate
	AppConfig *config.AppConfig
	Producer  sarama.SyncProducer
}

func Bootstrap(cfg *BootstrapConfig) {
	userRepo := db.NewUserRepository(cfg.DB)
	otpRepo := db.NewOTPRepository(cfg.DB)
	sessionRepo := db.NewSessionRepository(cfg.DB)
	deviceRepo := db.NewDeviceRepository(cfg.DB)

	userService := user.NewUserService(userRepo, otpRepo, sessionRepo, deviceRepo, cfg.Validate)
	if cfg.AppConfig != nil && cfg.AppConfig.Env == "dev" {
		userService.OTPDelivery = func(ctx context.Context, target string, channel entity.OTPChannel, code string) error {
			slog.FromContext(ctx).Info("otp.dev", "DEV OTP code generated",
				slog.String("target", target),
				slog.String("channel", string(channel)),
				slog.String("code", code),
			)
			return nil
		}
	}

	identityHandler := handlers.NewIdentityService(cfg.Validate, userService)

	routeCfg := &handlers.RouteConfig{
		AppEngine:       cfg.App,
		IdentityService: identityHandler,
	}
	routeCfg.RegisterRoutes()

	slog.Default().Info("config.bootstrap", "identity dependencies bootstrapped", slog.String(slog.TagService, cfg.AppConfig.ServiceName))
}
