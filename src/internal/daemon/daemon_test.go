package daemon

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"pulsehub_client/src/internal/config"
)

// fakeClient is a test double for APIClient.
type fakeClient struct {
	registerCalls []registerCall
	pingCalls     []string
	registerErr   error
	pingErr       error
}

type registerCall struct {
	hostID  string
	address string
}

func (f *fakeClient) Register(ctx context.Context, hostID, address string) error {
	f.registerCalls = append(f.registerCalls, registerCall{hostID, address})
	return f.registerErr
}

func (f *fakeClient) Ping(ctx context.Context, hostID string) error {
	f.pingCalls = append(f.pingCalls, hostID)
	return f.pingErr
}

// neverTicks returns a ticker that never fires. Useful for testing shutdown.
func neverTicks(d time.Duration) *time.Ticker {
	return time.NewTicker(100 * time.Hour) // effectively never fires during test
}

func TestDaemon_RegistersOnStart(t *testing.T) {
	cfg := &config.Config{
		HostID:  "test-01",
		Address: "10.0.0.5",
	}

	client := &fakeClient{}
	logger := slog.New(slog.NewTextHandler(&discardWriter{}, nil))

	d := New(client, cfg, logger, WithTicker(neverTicks))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go d.Run(ctx)

	time.Sleep(30 * time.Millisecond)
	cancel()

	if len(client.registerCalls) != 1 {
		t.Fatalf("expected 1 register call, got %d", len(client.registerCalls))
	}
	if client.registerCalls[0].hostID != "test-01" {
		t.Errorf("registered with wrong hostID: %s", client.registerCalls[0].hostID)
	}
}

func TestDaemon_ContinuesPingingAfterRegisterFailure(t *testing.T) {
	cfg := &config.Config{
		HostID:       "test-02",
		PingInterval: 10 * time.Millisecond,
	}

	client := &fakeClient{
		registerErr: assertError("register failed"),
	}

	logger := slog.New(slog.NewTextHandler(&discardWriter{}, nil))
	d := New(client, cfg, logger)

	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	_ = d.Run(ctx)

	if len(client.registerCalls) == 0 {
		t.Error("expected at least one register attempt")
	}
	if len(client.pingCalls) < 3 {
		t.Errorf("expected multiple pings even after register failure, got %d", len(client.pingCalls))
	}
}

func TestDaemon_StopsOnContextCancel(t *testing.T) {
	cfg := &config.Config{
		HostID:       "test-03",
		PingInterval: 10 * time.Millisecond,
	}

	client := &fakeClient{}
	logger := slog.New(slog.NewTextHandler(&discardWriter{}, nil))
	d := New(client, cfg, logger)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		_ = d.Run(ctx)
		close(done)
	}()

	time.Sleep(25 * time.Millisecond)
	cancel()

	select {
	case <-done:
		// good
	case <-time.After(100 * time.Millisecond):
		t.Fatal("daemon did not stop after context cancellation")
	}
}

// --- helpers ---

type discardWriter struct{}

func (d *discardWriter) Write(p []byte) (int, error) { return len(p), nil }

type assertError string

func (e assertError) Error() string { return string(e) }
