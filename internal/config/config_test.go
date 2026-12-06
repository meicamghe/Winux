package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("NEXAMONITOR_LISTEN", "")
	t.Setenv("NEXAMONITOR_VERSION", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddress != ":8443" {
		t.Fatalf("unexpected address: %q", cfg.ListenAddress)
	}
	if cfg.Version != "0.1.0-dev" {
		t.Fatalf("unexpected version: %q", cfg.Version)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	t.Setenv("NEXAMONITOR_LISTEN", ":not-a-port")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid port error")
	}
}
