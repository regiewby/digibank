package config

import (
	"github.com/IBM/sarama"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/regiewby/digibank/application-service/handlers"
	"github.com/regiewby/digibank/application-service/internal/repository/db"
	"github.com/regiewby/digibank/application-service/internal/server/config"
	"github.com/regiewby/digibank/application-service/internal/service/application"
	"github.com/regiewby/digibank/application-service/internal/temporal"
	"github.com/regiewby/digibank/common/slog"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB             *gorm.DB
	App            *gin.Engine
	Validate       *validator.Validate
	AppConfig      *config.AppConfig
	Producer       sarama.SyncProducer
	TemporalClient client.Client
}

type BootstrapResult struct {
	TemporalWorker worker.Worker
}

// Bootstrap wires repositories, Temporal worker + cron, services, handlers, and routes onto the Gin engine.
func Bootstrap(cfg *BootstrapConfig) *BootstrapResult {
	appRepo := db.NewApplicationRepository(cfg.DB)

	var wfClient temporal.WorkflowClient
	var wfWorker worker.Worker
	if cfg.TemporalClient != nil {
		wfClient = temporal.NewWorkflowClient(cfg.TemporalClient, TemporalTaskQueue(cfg.AppConfig))
		wfWorker = StartTemporalWorker(cfg.TemporalClient, cfg.AppConfig, appRepo, wfClient)
	}

	appService := application.NewApplicationService(appRepo, wfClient, cfg.Validate, TemporalDraftExpiryDuration(cfg.AppConfig))
	appHandler := handlers.NewApplicationService(cfg.Validate, appService)

	routeCfg := &handlers.RouteConfig{
		AppEngine:          cfg.App,
		ApplicationService: appHandler,
	}
	routeCfg.RegisterRoutes()

	slog.Default().Info("config.bootstrap", "application dependencies bootstrapped", slog.String(slog.TagService, cfg.AppConfig.ServiceName))
	return &BootstrapResult{
		TemporalWorker: wfWorker,
	}
}
