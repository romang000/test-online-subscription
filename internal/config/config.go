package config

import (
	"fmt"
	"github.com/spf13/viper"
	"time"
)

type HttpServer struct {
	Address string        `mapstructure:"address"`
	Timeout time.Duration `mapstructure:"timeout"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
}

type Config struct {
	Env      string         `mapstructure:"env"`
	Http     HttpServer     `mapstructure:"http"`
	DataBase DatabaseConfig `mapstructure:"data"`
}

func LoadConfig(path string) (Config, error) {
	var config Config
	
	viper.SetConfigFile(path)
	
	if err := viper.ReadInConfig(); err != nil {
		return config, fmt.Errorf("failed to read config file: %w", err)
	}
	
	if err := viper.Unmarshal(&config); err != nil {
		return config, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	
	return config, nil
}
