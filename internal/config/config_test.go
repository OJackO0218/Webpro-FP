package config_test

import (
	"testing"

	"github.com/OJackO0218/Webpro-FP/internal/config"
)

func TestConfigValidateProduction(t *testing.T) {
	devCfg := &config.Config{AppEnv: "development", SessionSecret: "short"}
	if err := devCfg.Validate(); err != nil {
		t.Fatalf("expected dev config to pass, got %v", err)
	}

	weakProd := &config.Config{
		AppEnv:        "production",
		SessionSecret: "change_me_session_secret_32_bytes_min",
		DBPassword:    "strong-prod-password",
	}
	if err := weakProd.Validate(); err == nil {
		t.Fatalf("expected placeholder SESSION_SECRET to fail in production")
	}

	validProd := &config.Config{
		AppEnv:        "production",
		SessionSecret: "0123456789abcdef0123456789abcdef",
		DBPassword:    "strong-prod-password",
	}
	if err := validProd.Validate(); err != nil {
		t.Fatalf("expected valid prod config to pass, got %v", err)
	}
}
