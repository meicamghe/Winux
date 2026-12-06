package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ListenAddress string
	Version       string
}

func Load() (Config, error) {
	cfg := Config{
		ListenAddress: env("NEXAMONITOR_LISTEN", ":8443"),
		Version:       env("NEXAMONITOR_VERSION", "0.1.0-dev"),
	}
	if strings.TrimSpace(cfg.ListenAddress) == "" {
		return Config{}, fmt.Errorf("NEXAMONITOR_LISTEN must not be empty")
	}
	if _, err := strconv.Atoi(strings.TrimPrefix(cfg.ListenAddress, ":")); strings.HasPrefix(cfg.ListenAddress, ":") && err != nil {
		return Config{}, fmt.Errorf("invalid listen port: %w", err)
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
