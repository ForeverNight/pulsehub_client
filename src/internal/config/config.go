package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"gopkg.in/ini.v1"
)

// Config holds all runtime configuration for the client.
type Config struct {
	ServerURL    string
	HostID       string
	Address      string // optional
	PingInterval time.Duration

	ConfigFile string // path that was actually loaded (for logging)
}

// Implement ConfigProvider for convenience so *Config can be passed directly to Daemon.
func (c *Config) GetHostID() string       { return c.HostID }
func (c *Config) GetAddress() string      { return c.Address }
func (c *Config) GetPingInterval() time.Duration { return c.PingInterval }

// Load reads configuration with the following precedence (highest to lowest):
//
// 1. --config flag (explicit override)                                   [client addition]
// 2. Environment variables (PULSEHUB_*)                                  [matches server]
// 3. Local config next to the executable:
//      - Windows: pulse.ini (preferred), pulse.conf
//      - Unix:    pulse.conf
// 4. System config:
//      - Windows: %ProgramData%\Pulsehub\pulse.ini
//      - Unix:    /etc/pulsehub/pulse.conf
// 5. Built-in defaults
//
// This order is intentionally kept very close to the server’s config loader
// (pulsehub/src/config/index.js), with "pulse" instead of "pulsed".
func Load() (*Config, error) {
	cfg := &Config{
		PingInterval: 30 * time.Second,
	}

	// Parse command line first so we know if --config was given
	configPath := flag.String("config", "", "Path to configuration file (INI format)")
	flag.Parse()

	if *configPath != "" {
		// Highest priority: explicit --config
		if _, err := os.Stat(*configPath); err != nil {
			return nil, fmt.Errorf("config file not found: %s", *configPath)
		}
		data, err := os.ReadFile(*configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file %s: %w", *configPath, err)
		}
		if err := parseINIContent(cfg, data); err != nil {
			return nil, fmt.Errorf("failed to parse config from %s: %w", *configPath, err)
		}
		cfg.ConfigFile = *configPath
	} else {
		// 1. Load system config first (if present)
		sysPath := systemConfigPath()
		if _, err := os.Stat(sysPath); err == nil {
			data, err := os.ReadFile(sysPath)
			if err != nil {
				return nil, fmt.Errorf("failed to read system config %s: %w", sysPath, err)
			}
			if err := parseINIContent(cfg, data); err != nil {
				return nil, fmt.Errorf("failed to parse system config %s: %w", sysPath, err)
			}
			cfg.ConfigFile = sysPath
		}

		// 2. Load local config next to the executable (overrides system)
		//    On Windows we try pulse.ini first, then pulse.conf (like the server)
		exeDir := getExecutableDir()
		localCandidates := []string{"pulse.conf"}
		if runtime.GOOS == "windows" {
			localCandidates = []string{"pulse.ini", "pulse.conf"}
		}

		for _, name := range localCandidates {
			localPath := filepath.Join(exeDir, name)
			if _, err := os.Stat(localPath); err == nil {
				data, err := os.ReadFile(localPath)
				if err != nil {
					return nil, fmt.Errorf("failed to read local config %s: %w", localPath, err)
				}
				if err := parseINIContent(cfg, data); err != nil {
					return nil, fmt.Errorf("failed to parse local config %s: %w", localPath, err)
				}
				cfg.ConfigFile = localPath
				break
			}
		}
	}

	// Environment variables always win (matches server behavior)
	defaultApplyEnvOverrides(cfg)

	// Basic validation
	if cfg.ServerURL == "" {
		return nil, fmt.Errorf("server url is required (set via config file or PULSEHUB_SERVER_URL)")
	}
	if cfg.HostID == "" {
		// Fall back to hostname if not provided - very convenient for many deployments
		hostname, err := os.Hostname()
		if err != nil || hostname == "" {
			return nil, fmt.Errorf("host_id is required (set via config file or PULSEHUB_HOST_ID)")
		}
		cfg.HostID = hostname
	}

	return cfg, nil
}

// getExecutableDir returns the directory containing the running executable.
// This matches the server's approach of looking "next to the binary" rather than cwd.
func getExecutableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func systemConfigPath() string {
	switch runtime.GOOS {
	case "windows":
		programData := os.Getenv("ProgramData")
		if programData == "" {
			programData = `C:\ProgramData`
		}
		return filepath.Join(programData, "Pulsehub", "pulse.ini")
	default:
		return "/etc/pulse.conf"
	}
}

// loadFromINI is kept for backward compatibility with any external callers.
// Prefer ParseConfig for new testable code.
func loadFromINI(cfg *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return parseINIContent(cfg, data)
}

// parseINIContent is the pure, testable core of INI parsing.
// It does not touch the filesystem or environment.
func parseINIContent(cfg *Config, data []byte) error {
	f, err := ini.Load(data)
	if err != nil {
		return err
	}

	// Flat keys (top level, no sections required)
	if v := f.Section("").Key("url").String(); v != "" {
		cfg.ServerURL = v
	}
	if v := f.Section("").Key("host_id").String(); v != "" {
		cfg.HostID = v
	}
	if v := f.Section("").Key("address").String(); v != "" {
		cfg.Address = v
	}
	if v := f.Section("").Key("ping_interval").String(); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("invalid ping_interval %q: %w", v, err)
		}
		cfg.PingInterval = d
	}

	return nil
}

// ParseConfig is a testable entrypoint. It parses raw INI content and applies
// environment overrides. Ideal for unit tests.
func ParseConfig(data []byte, getEnv envGetter) (*Config, error) {
	cfg := &Config{
		PingInterval: 30 * time.Second,
	}

	if err := parseINIContent(cfg, data); err != nil {
		return nil, err
	}

	applyEnvOverrides(cfg, getEnv)
	return cfg, nil
}

// envGetter and other function types allow injecting test doubles.
type envGetter func(string) string

func applyEnvOverrides(cfg *Config, getEnv envGetter) {
	if getEnv == nil {
		getEnv = os.Getenv
	}

	if v := getEnv("PULSEHUB_SERVER_URL"); v != "" {
		cfg.ServerURL = v
	}
	if v := getEnv("PULSEHUB_HOST_ID"); v != "" {
		cfg.HostID = v
	}
	if v := getEnv("PULSEHUB_ADDRESS"); v != "" {
		cfg.Address = v
	}
	if v := getEnv("PULSEHUB_PING_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.PingInterval = d
		}
	}
}

// For production use
func defaultApplyEnvOverrides(cfg *Config) {
	applyEnvOverrides(cfg, nil)
}
