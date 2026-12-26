package app

import (
	"errors"
	"net/url"
	"strings"
)

type Environment string

const (
	EnvironmentDevelopment Environment = "development"
	EnvironmentProduction  Environment = "production"
)

type Config struct {
	Environment      Environment
	BotToken         string
	DBPath           string
	TelegramProxyURL *url.URL
}

func loadConfig(getenv func(string) string) (Config, error) {
	cfg := Config{
		BotToken: strings.TrimSpace(getenv("BOT_TOKEN")),
		DBPath:   getenv("DB_PATH"),
	}

	switch env := strings.TrimSpace(getenv("APP_ENV")); Environment(env) {
	case EnvironmentDevelopment:
		cfg.Environment = EnvironmentDevelopment
	case EnvironmentProduction:
		cfg.Environment = EnvironmentProduction
	default:
		return Config{}, errors.New(`APP_ENV must be "development" or "production"`)
	}

	if cfg.BotToken == "" {
		return Config{}, errors.New("BOT_TOKEN is required")
	}
	if strings.TrimSpace(cfg.DBPath) == "" {
		return Config{}, errors.New("DB_PATH is required")
	}

	if cfg.Environment == EnvironmentDevelopment {
		rawProxy := strings.TrimSpace(getenv("TELEGRAM_PROXY_URL"))
		if rawProxy == "" {
			return Config{}, errors.New("TELEGRAM_PROXY_URL is required in development")
		}

		proxyURL, err := url.Parse(rawProxy)
		if err != nil || !validProxyURL(proxyURL) {
			return Config{}, errors.New("TELEGRAM_PROXY_URL must be a valid proxy URL")
		}
		cfg.TelegramProxyURL = proxyURL
	}

	return cfg, nil
}

func validProxyURL(proxyURL *url.URL) bool {
	switch proxyURL.Scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return false
	}
	return proxyURL.Hostname() != ""
}
