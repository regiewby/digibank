package config

import (
	"log/slog"

	"github.com/IBM/sarama"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/application-service/internal/server/config"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB        *gorm.DB
	App       *gin.Engine
	Log       *slog.Logger
	Validate  *validator.Validate
	AppConfig *config.AppConfig
	Producer  sarama.SyncProducer
}

// Bootstrap wires repositories, services, handlers, and routes onto the Gin engine.
func Bootstrap(cfg *BootstrapConfig) {
	// TODO: initialize repositories, services, handlers, and register routes
	cfg.Log.Info("Application dependencies bootstrapped", "service", cfg.AppConfig.ServiceName)
}
