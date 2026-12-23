package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestLoadConfig_Success(t *testing.T) {
	viper.Reset()

	envVars := []string{"DB_NAME", "SERVER_PORT"}
	oldEnv := make(map[string]string)
	for _, key := range envVars {
		oldEnv[key] = os.Getenv(key)
		os.Unsetenv(key)
	}
	defer func() {
		for key, val := range oldEnv {
			if val != "" {
				os.Setenv(key, val)
			}
		}
		viper.Reset()
	}()

	tempDir, err := os.MkdirTemp("", "configtest")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	envContent := []byte(`DB_NAME=test.db
SERVER_PORT=8080
RATE_LIMIT_PER_MINUTE=30
`)
	envFile := filepath.Join(tempDir, ".env")
	if err := os.WriteFile(envFile, envContent, 0o644); err != nil {
		t.Fatalf("failed to write .env file: %v", err)
	}

	cfg, err := LoadConfig(tempDir)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.DBName != "test.db" {
		t.Errorf("expected DBName 'test.db', got '%s'", cfg.DBName)
	}
	if cfg.ServerPort != "8080" {
		t.Errorf("expected SERVER_PORT '8080', got '%s'", cfg.ServerPort)
	}
	if cfg.RateLimitPerMinute != 30 {
		t.Errorf("expected RateLimitPerMinute 30, got %d", cfg.RateLimitPerMinute)
	}
}

func TestLoadConfig_Defaults(t *testing.T) {
	viper.Reset()

	envVars := []string{"DB_NAME", "SERVER_PORT", "RATE_LIMIT_PER_MINUTE"}
	oldEnv := make(map[string]string)
	for _, key := range envVars {
		oldEnv[key] = os.Getenv(key)
		os.Unsetenv(key)
	}
	defer func() {
		for key, val := range oldEnv {
			if val != "" {
				os.Setenv(key, val)
			}
		}
		viper.Reset()
	}()

	tempDir, err := os.MkdirTemp("", "configtest")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	envContent := []byte(`DB_NAME=test.db
SERVER_PORT=8080
`)
	envFile := filepath.Join(tempDir, ".env")
	if err := os.WriteFile(envFile, envContent, 0o644); err != nil {
		t.Fatalf("failed to write .env file: %v", err)
	}

	cfg, err := LoadConfig(tempDir)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.RateLimitPerMinute != 60 {
		t.Errorf("expected default RateLimitPerMinute 60, got %d", cfg.RateLimitPerMinute)
	}
}

func TestLoadConfig_MissingFile_UsesEnvironment(t *testing.T) {
	viper.Reset()
	defer viper.Reset()

	t.Setenv("DB_NAME", "/app/db/env.db")
	t.Setenv("API_KEY", "env-secret-key")
	t.Setenv("PROXY_MODE", "cloudflare")
	t.Setenv("RATE_LIMIT_PER_MINUTE", "")

	tempDir, err := os.MkdirTemp("", "configtest")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	cfg, err := LoadConfig(tempDir)
	if err != nil {
		t.Fatalf("expected no error when .env file is missing, got %v", err)
	}

	if cfg.DBName != "/app/db/env.db" {
		t.Errorf("expected DBName from environment, got '%s'", cfg.DBName)
	}
	if cfg.APIKey != "env-secret-key" {
		t.Errorf("expected APIKey from environment, got '%s'", cfg.APIKey)
	}
	if cfg.ProxyMode != "cloudflare" {
		t.Errorf("expected ProxyMode from environment, got '%s'", cfg.ProxyMode)
	}
	if cfg.RateLimitPerMinute != 60 {
		t.Errorf("expected default RateLimitPerMinute 60, got %d", cfg.RateLimitPerMinute)
	}
}

func TestLoadConfig_ReplacesLegacyNewsURL(t *testing.T) {
	viper.Reset()

	oldNewsURL := os.Getenv("NEWS_URL")
	os.Unsetenv("NEWS_URL")
	defer func() {
		if oldNewsURL != "" {
			os.Setenv("NEWS_URL", oldNewsURL)
		}
		viper.Reset()
	}()

	tempDir, err := os.MkdirTemp("", "configtest")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	envContent := []byte(`NEWS_URL=https://gita.cherkasyoblenergo.com/obl-main-controller/api/news2?size=18&category=1&page=0
`)
	envFile := filepath.Join(tempDir, ".env")
	if err := os.WriteFile(envFile, envContent, 0o644); err != nil {
		t.Fatalf("failed to write .env file: %v", err)
	}

	cfg, err := LoadConfig(tempDir)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.NewsURL != DefaultNewsURL {
		t.Errorf("expected legacy NEWS_URL to be replaced with %q, got %q", DefaultNewsURL, cfg.NewsURL)
	}
}
