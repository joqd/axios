package app

import "testing"

func env(values map[string]string) func(string) string {
	return func(key string) string {
		return values[key]
	}
}

func TestLoadConfigDevelopment(t *testing.T) {
	cfg, err := loadConfig(env(map[string]string{
		"APP_ENV":            "development",
		"BOT_TOKEN":          "123:token",
		"DB_PATH":            "bot.db",
		"TELEGRAM_PROXY_URL": "socks5://127.0.0.1:10808",
	}))
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.Environment != EnvironmentDevelopment {
		t.Fatalf("environment = %q, want development", cfg.Environment)
	}
	if cfg.TelegramProxyURL == nil || cfg.TelegramProxyURL.String() != "socks5://127.0.0.1:10808" {
		t.Fatalf("proxy = %v, want socks5://127.0.0.1:10808", cfg.TelegramProxyURL)
	}
}

func TestLoadConfigRejectsMissingDevelopmentProxy(t *testing.T) {
	_, err := loadConfig(env(map[string]string{
		"APP_ENV":   "development",
		"BOT_TOKEN": "123:token",
		"DB_PATH":   "bot.db",
	}))
	if err == nil {
		t.Fatal("loadConfig succeeded without TELEGRAM_PROXY_URL in development")
	}
}

func TestLoadConfigRejectsInvalidEnvironment(t *testing.T) {
	for _, appEnv := range []string{"", "staging", "dev", "PRODUCTION"} {
		t.Run(appEnv, func(t *testing.T) {
			_, err := loadConfig(env(map[string]string{
				"APP_ENV":            appEnv,
				"BOT_TOKEN":          "123:token",
				"DB_PATH":            "bot.db",
				"TELEGRAM_PROXY_URL": "socks5://127.0.0.1:10808",
			}))
			if err == nil {
				t.Fatalf("loadConfig accepted APP_ENV=%q", appEnv)
			}
		})
	}
}

func TestLoadConfigProductionIgnoresProxy(t *testing.T) {
	cfg, err := loadConfig(env(map[string]string{
		"APP_ENV":            "production",
		"BOT_TOKEN":          "123:token",
		"DB_PATH":            "bot.db",
		"TELEGRAM_PROXY_URL": "not a valid url",
	}))
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.Environment != EnvironmentProduction {
		t.Fatalf("environment = %q, want production", cfg.Environment)
	}
	if cfg.TelegramProxyURL != nil {
		t.Fatalf("proxy = %v, want nil in production", cfg.TelegramProxyURL)
	}
}

func TestLoadConfigRejectsInvalidDevelopmentProxy(t *testing.T) {
	for _, proxy := range []string{"not a url", "ftp://127.0.0.1:21", "socks5://"} {
		t.Run(proxy, func(t *testing.T) {
			_, err := loadConfig(env(map[string]string{
				"APP_ENV":            "development",
				"BOT_TOKEN":          "123:token",
				"DB_PATH":            "bot.db",
				"TELEGRAM_PROXY_URL": proxy,
			}))
			if err == nil {
				t.Fatalf("loadConfig accepted proxy %q", proxy)
			}
		})
	}
}

func TestLoadConfigRejectsMissingRequiredValues(t *testing.T) {
	for _, missing := range []string{"BOT_TOKEN", "DB_PATH"} {
		t.Run(missing, func(t *testing.T) {
			values := map[string]string{
				"APP_ENV":            "development",
				"BOT_TOKEN":          "123:token",
				"DB_PATH":            "bot.db",
				"TELEGRAM_PROXY_URL": "socks5://127.0.0.1:10808",
			}
			values[missing] = ""
			if _, err := loadConfig(env(values)); err == nil {
				t.Fatalf("loadConfig accepted empty %s", missing)
			}
		})
	}
}
