package main

import (
	"context"
	"fmt"
	"os"

	"github.com/regiewby/digibank/application-service/internal/config"
	"github.com/regiewby/digibank/application-service/internal/server"
)

func main() {
	viperCfg := config.NewViper()
	appConfig := config.NewAppConfig(viperCfg)
	log := config.NewLogger(appConfig)
	db := config.NewDatabase(appConfig, log)
	validate := config.NewValidator(viperCfg)
	producer := config.NewKafkaProducer(appConfig, log)
	app := config.NewGinEngine(appConfig, log)

	config.Bootstrap(&config.BootstrapConfig{
		DB:        db,
		App:       app,
		Log:       log,
		Validate:  validate,
		AppConfig: appConfig,
		Producer:  producer,
	})

	cleanups := []func(context.Context) error{
		func(_ context.Context) error {
			if producer != nil {
				log.Info("Closing Kafka producer...")
				if err := producer.Close(); err != nil {
					return fmt.Errorf("close kafka producer: %w", err)
				}
			}
			return nil
		},
		func(_ context.Context) error {
			if db != nil {
				sqlDB, err := db.DB()
				if err != nil {
					return fmt.Errorf("get sql.DB for close: %w", err)
				}
				log.Info("Closing database connection...")
				if err := sqlDB.Close(); err != nil {
					return fmt.Errorf("close database: %w", err)
				}
			}
			return nil
		},
	}

	if err := server.Serve(app, appConfig, log, cleanups...); err != nil {
		log.Error("Server terminated with error", "error", err)
		os.Exit(1)
	}
}
