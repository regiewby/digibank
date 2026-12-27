package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/regiewby/digibank/application-service/internal/server/config"
	"github.com/regiewby/digibank/common/slog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const gormLogTag = "config.gorm"

func NewDatabase(appConfig *config.AppConfig) *gorm.DB {
	slog.Default().Info(gormLogTag, "Initializing database connections...")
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
		Logger: logger.New(&slogWriter{}, logger.Config{
			SlowThreshold:             time.Second * 5,
			Colorful:                  false,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
			LogLevel:                  logger.Info,
		}),
	})
	if err != nil {
		slog.Default().Error(gormLogTag, "failed to connect database", slog.Err(err))
		os.Exit(1)
	}

	connection, err := db.DB()
	if err != nil {
		slog.Default().Error(gormLogTag, "failed to get sql.DB from gorm", slog.Err(err))
		os.Exit(1)
	}

	connection.SetMaxIdleConns(idleConnection)
	connection.SetMaxOpenConns(maxConnection)
	connection.SetConnMaxLifetime(time.Second * time.Duration(maxLifeTimeConnection))

	return db
}

type slogWriter struct{}

func (l *slogWriter) Printf(message string, args ...any) {
	slog.Default().Debug("gorm", strings.TrimRight(fmt.Sprintf(message, args...), "\n"))
}
