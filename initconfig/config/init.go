package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

func Load() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./initconfig/config/")

	err := viper.ReadInConfig()
	if err != nil {
		return fmt.Errorf("failed to read local config: %v", err)
	}

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	return nil
}
