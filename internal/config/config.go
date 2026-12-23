package config

import (
	"errors"
	"log"
	"strings"

	"github.com/spf13/viper"
)

var AppVersion = "dev"

const (
	DefaultNewsURL = "https://www.cherkasyoblenergo.com/api/v1/posts/category/news?lang=uk&page=0&size=20"
	legacyNewsPath = "obl-main-controller/api/news2"
)

type Config struct {
	DBName     string `mapstructure:"DB_NAME"`
	ServerPort string `mapstructure:"SERVER_PORT"`
	LogLevel   string `mapstructure:"LOG_LEVEL"`
	NewsURL    string `mapstructure:"NEWS_URL"`

	RateLimitPerMinute int `mapstructure:"RATE_LIMIT_PER_MINUTE"`

	APIKey string `mapstructure:"API_KEY"`

	ProxyMode string `mapstructure:"PROXY_MODE"`
}

func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.SetDefault("RATE_LIMIT_PER_MINUTE", 60)
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("NEWS_URL", DefaultNewsURL)
	viper.SetDefault("PROXY_MODE", "none")

	// AutomaticEnv alone is not enough for Unmarshal: keys without a default
	// (DB_NAME, API_KEY) would be ignored when there is no .env file.
	for _, key := range []string{
		"DB_NAME", "SERVER_PORT", "LOG_LEVEL", "NEWS_URL",
		"RATE_LIMIT_PER_MINUTE", "API_KEY", "PROXY_MODE",
	} {
		if err = viper.BindEnv(key); err != nil {
			return
		}
	}
	viper.AutomaticEnv()

	// The .env file is optional: in Docker the variables come from env_file.
	if err = viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return
		}
		log.Println("No .env config file found, using environment variables")
		err = nil
	}

	err = viper.Unmarshal(&config)
	if err != nil {
		return
	}

	if strings.Contains(config.NewsURL, legacyNewsPath) {
		log.Printf("NEWS_URL points to the retired legacy API (%s), using %s instead", config.NewsURL, DefaultNewsURL)
		config.NewsURL = DefaultNewsURL
	}
	return
}
