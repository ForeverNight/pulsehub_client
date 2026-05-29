package config

import (
	"testing"
	"time"
)

func TestParseConfig_Success(t *testing.T) {
	ini := []byte(`
url = http://example.com:8080
host_id = my-server-01
address = 192.168.1.100
ping_interval = 45s
`)

	cfg, err := ParseConfig(ini, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.ServerURL != "http://example.com:8080" {
		t.Errorf("ServerURL = %s, want http://example.com:8080", cfg.ServerURL)
	}
	if cfg.HostID != "my-server-01" {
		t.Errorf("HostID = %s, want my-server-01", cfg.HostID)
	}
	if cfg.Address != "192.168.1.100" {
		t.Errorf("Address = %s, want 192.168.1.100", cfg.Address)
	}
	if cfg.PingInterval != 45*time.Second {
		t.Errorf("PingInterval = %s, want 45s", cfg.PingInterval)
	}
}

func TestParseConfig_EnvOverrides(t *testing.T) {
	ini := []byte(`url = http://from-file.com`)

	getEnv := func(key string) string {
		switch key {
		case "PULSEHUB_SERVER_URL":
			return "http://from-env.com"
		case "PULSEHUB_HOST_ID":
			return "env-host"
		default:
			return ""
		}
	}

	cfg, err := ParseConfig(ini, getEnv)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.ServerURL != "http://from-env.com" {
		t.Errorf("ServerURL = %s, want from env", cfg.ServerURL)
	}
	if cfg.HostID != "env-host" {
		t.Errorf("HostID = %s, want from env", cfg.HostID)
	}
}

func TestParseConfig_Defaults(t *testing.T) {
	ini := []byte(`url = http://example.com`)

	cfg, err := ParseConfig(ini, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.PingInterval != 30*time.Second {
		t.Errorf("expected default PingInterval 30s, got %s", cfg.PingInterval)
	}
}

func TestParseConfig_InvalidDuration(t *testing.T) {
	ini := []byte(`ping_interval = not-a-duration`)

	_, err := ParseConfig(ini, nil)
	if err == nil {
		t.Fatal("expected error for invalid ping_interval")
	}
}

func TestParseConfig_AllowsMissingURL(t *testing.T) {
	// ParseConfig is intentionally lenient.
	// Validation (requiring url + host_id) happens in Load().
	ini := []byte(`host_id = only-host`)

	cfg, err := ParseConfig(ini, nil)
	if err != nil {
		t.Fatalf("ParseConfig should not fail on missing URL: %v", err)
	}
	if cfg.HostID != "only-host" {
		t.Errorf("HostID not parsed correctly")
	}
}


