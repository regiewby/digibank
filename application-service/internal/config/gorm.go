package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/regiewby/digibank/application-service/internal/server/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDatabase(appConfig *config.AppConfig, log *slog.Logger) *gorm.DB {
	if log == nil {
		log = slog.Default()
	}

	log.Info("Initializing database connections...")
	username := appConfig.Database.Username
	password := appConfig.Database.Password
	host := appConfig.Database.Host
	port := appConfig.Database.Port
	database := appConfig.Database.Name
	idleConnection := appConfig.Database.Pool.Idle
	maxConnection := appConfig.Database.Pool.Max
	maxLifeTimeConnection := appConfig.Database.Pool.Lifetime

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", username, password, host, port, database)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.New(&slogWriter{Logger: log}, logger.Config{
			SlowThreshold:             time.Second * 5,
			Colorful:                  false,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
			LogLevel:                  logger.Info,
		}),
	})
	if err != nil {
		log.Error("failed to connect database", "error", err)
		os.Exit(1)
	}

	connection, err := db.DB()
	if err != nil {
		log.Error("failed to get sql.DB from gorm", "error", err)
		os.Exit(1)
	}

	connection.SetMaxIdleConns(idleConnection)
	connection.SetMaxOpenConns(maxConnection)
	connection.SetConnMaxLifetime(time.Second * time.Duration(maxLifeTimeConnection))

	return db
}

type slogWriter struct {
	Logger *slog.Logger
}

func (l *slogWriter) Printf(message string, args ...any) {
	l.Logger.Debug(strings.TrimRight(fmt.Sprintf(message, args...), "\n"))
}
