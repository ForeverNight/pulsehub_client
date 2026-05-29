package daemon

import (
	"context"
	"log/slog"
	"time"
)

// APIClient defines the operations the daemon needs from the remote server.
// This interface allows injecting a real client or a mock for testing.
type APIClient interface {
	Register(ctx context.Context, hostID, address string) error
	Ping(ctx context.Context, hostID string) error
}

// ConfigProvider is a minimal interface so the Daemon does not depend on the
// full *config.Config struct. This improves testability.
type ConfigProvider interface {
	GetHostID() string
	GetAddress() string
	GetPingInterval() time.Duration
}

// Daemon owns the registration and periodic ping lifecycle.
type Daemon struct {
	client       APIClient
	cfg          ConfigProvider
	logger       *slog.Logger
	newTicker    func(d time.Duration) *time.Ticker // injectable for testing
}

// DaemonOption configures a Daemon.
type DaemonOption func(*Daemon)

// WithTicker allows injecting a custom ticker factory. Primarily used in tests
// to control time without real delays.
func WithTicker(fn func(d time.Duration) *time.Ticker) DaemonOption {
	return func(d *Daemon) {
		d.newTicker = fn
	}
}

// New creates a Daemon with its dependencies injected.
func New(client APIClient, cfg ConfigProvider, logger *slog.Logger, opts ...DaemonOption) *Daemon {
	d := &Daemon{
		client:    client,
		cfg:       cfg,
		logger:    logger,
		newTicker: time.NewTicker,
	}

	for _, opt := range opts {
		opt(d)
	}

	return d
}

// Run starts the daemon and blocks until the context is cancelled.
func (d *Daemon) Run(ctx context.Context) error {
	// Best-effort registration at startup
	registerCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := d.client.Register(registerCtx, d.cfg.GetHostID(), d.cfg.GetAddress()); err != nil {
		d.logger.Warn("initial register failed (will continue with pings)", "error", err)
	} else {
		d.logger.Info("host registered successfully")
	}

	ticker := d.newTicker(d.cfg.GetPingInterval())
	defer ticker.Stop()

	d.logger.Info("entering ping loop")

	for {
		select {
		case <-ctx.Done():
			d.logger.Info("shutting down cleanly")
			return ctx.Err()

		case <-ticker.C:
			pingCtx, cancelPing := context.WithTimeout(ctx, 15*time.Second)

			if err := d.client.Ping(pingCtx, d.cfg.GetHostID()); err != nil {
				d.logger.Warn("ping failed", "error", err)
			} else {
				d.logger.Debug("ping successful")
			}
			cancelPing()
		}
	}
}
