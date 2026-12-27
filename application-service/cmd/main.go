package main

import (
	"context"
	"fmt"
	"os"

	"github.com/regiewby/digibank/application-service/internal/config"
	"github.com/regiewby/digibank/application-service/internal/server"
	"github.com/regiewby/digibank/common/slog"
)

const logTag = "cmd.main"

func main() {
	viperCfg := config.NewViper()
	appConfig := config.NewAppConfig(viperCfg)

	slog.Init(slog.Config{
		ServiceName: appConfig.ServiceName,
		Env:         appConfig.Env,
		LogLevel:    appConfig.Logger.LogLevel,
		LogFormat:   appConfig.Logger.LogFormat,
		AddSource:   true,
	})

	db := config.NewDatabase(appConfig)
	validate := config.NewValidator(viperCfg)
	producer := config.NewKafkaProducer(appConfig)
	temporalClient := config.NewTemporalClient(appConfig)
	app := config.NewGinEngine(appConfig)

	boot := config.Bootstrap(&config.BootstrapConfig{
		DB:             db,
		App:            app,
		Validate:       validate,
		AppConfig:      appConfig,
		Producer:       producer,
		TemporalClient: temporalClient,
	})

	cleanups := []func(context.Context) error{
		func(ctx context.Context) error {
			if boot != nil && boot.TemporalWorker != nil {
				slog.FromContext(ctx).Info(logTag, "Stopping Temporal worker...")
				boot.TemporalWorker.Stop()
			}
			return nil
		},
		func(ctx context.Context) error {
			if temporalClient != nil {
				slog.FromContext(ctx).Info(logTag, "Closing Temporal client...")
				temporalClient.Close()
			}
			return nil
		},
		func(ctx context.Context) error {
			if producer != nil {
				slog.FromContext(ctx).Info(logTag, "Closing Kafka producer...")
				if err := producer.Close(); err != nil {
					return fmt.Errorf("close kafka producer: %w", err)
				}
			}
			return nil
		},
		func(ctx context.Context) error {
			if db != nil {
				sqlDB, err := db.DB()
				if err != nil {
					return fmt.Errorf("get sql.DB for close: %w", err)
				}
				slog.FromContext(ctx).Info(logTag, "Closing database connection...")
				if err := sqlDB.Close(); err != nil {
					return fmt.Errorf("close database: %w", err)
				}
			}
			return nil
		},
	}

	if err := server.Serve(app, appConfig, cleanups...); err != nil {
		slog.Default().Error(logTag, "Server terminated with error", slog.Err(err))
		os.Exit(1)
	}
}
