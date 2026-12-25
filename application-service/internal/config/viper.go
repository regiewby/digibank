package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/regiewby/digibank/application-service/internal/server/config"
	"github.com/spf13/viper"
)

func NewViper() *viper.Viper {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("json")
	v.AddConfigPath("./../")
	v.AddConfigPath("./")
	if err := v.ReadInConfig(); err != nil {
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	return v
}

func NewAppConfig(v *viper.Viper) *config.AppConfig {
	data, err := os.ReadFile(v.ConfigFileUsed())
	if err != nil {
		panic(fmt.Errorf("fatal error reading config file %q: %w", v.ConfigFileUsed(), err))
	}

	var appConfig config.AppConfig
	if err := json.Unmarshal(data, &appConfig); err != nil {
		panic(fmt.Errorf("fatal error unmarshaling config file %q: %w", v.ConfigFileUsed(), err))
	}

	return &appConfig
}
