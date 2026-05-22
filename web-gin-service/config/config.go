package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Server ServerConfig `mapstructure:"server"`
	GRPC   GRPCConfig   `mapstructure:"grpc"`
	JWT    JWTConfig    `mapstructure:"jwt"`
}

type ServerConfig struct {
	HTTPPort int `mapstructure:"http_port"`
}

type GRPCConfig struct {
	LogicHost string `mapstructure:"logic_host"`
	LogicPort int    `mapstructure:"logic_port"`
}

type JWTConfig struct {
	Secret string `mapstructure:"secret"`
}

func (g *GRPCConfig) Target() string {
	return fmt.Sprintf("%s:%d", g.LogicHost, g.LogicPort)
}

var AppConfig *Config

func Load(path string) error {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	AppConfig = &Config{}
	if err := viper.Unmarshal(AppConfig); err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}

	return nil
}
