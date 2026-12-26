package config

import (
	"github.com/IBM/sarama"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/common/slog"
	"github.com/regiewby/digibank/identity-service/handlers"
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
	userService := user.NewUserService(userRepo, cfg.Validate)
	identityHandler := handlers.NewIdentityService(cfg.Validate, userService)

	routeCfg := &handlers.RouteConfig{
		AppEngine:       cfg.App,
		IdentityService: identityHandler,
	}
	routeCfg.RegisterRoutes()

	slog.Default().Info("config.bootstrap", "identity dependencies bootstrapped", slog.String(slog.TagService, cfg.AppConfig.ServiceName))
}
