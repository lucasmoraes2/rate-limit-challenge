package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ServerPort         string        `mapstructure:"SERVER_PORT"`
	RedisHost          string        `mapstructure:"REDIS_HOST"`
	RedisPort          string        `mapstructure:"REDIS_PORT"`
	RedisPassword      string        `mapstructure:"REDIS_PASSWORD"`
	RedisDB            int           `mapstructure:"REDIS_DB"`
	RateLimitWindow    time.Duration `mapstructure:"RATE_LIMIT_WINDOW_SECONDS"`
	IPMaxReqs          int           `mapstructure:"RATE_LIMIT_IP_MAX_REQS"`
	IPBlockDuration    time.Duration `mapstructure:"RATE_LIMIT_IP_BLOCK_SECONDS"`
	TokenMaxReqs       int           `mapstructure:"RATE_LIMIT_TOKEN_MAX_REQS"`
	TokenBlockDuration time.Duration `mapstructure:"RATE_LIMIT_TOKEN_BLOCK_SECONDS"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
