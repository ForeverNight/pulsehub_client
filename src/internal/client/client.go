package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// Client handles communication with the PulseHub server.
type Client struct {
	baseURL string
	c       *retryablehttp.Client
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient allows injecting a custom *http.Client (and its Transport).
// This is the primary seam for unit testing the client without real network calls.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if c.c != nil {
			c.c.HTTPClient = hc
		}
	}
}

// New creates a new API client with sensible retry behavior for a long-running daemon.
func New(baseURL string, opts ...Option) *Client {
	rc := retryablehttp.NewClient()
	rc.RetryMax = 5
	rc.RetryWaitMin = 300 * time.Millisecond
	rc.RetryWaitMax = 4 * time.Second
	rc.Backoff = retryablehttp.DefaultBackoff
	rc.HTTPClient = &http.Client{
		Timeout: 10 * time.Second,
	}

	// Silence the noisy internal logger (it writes directly to stderr).
	// We handle all important logging ourselves in the daemon loop.
	rc.Logger = nil

	c := &Client{
		baseURL: baseURL,
		c:       rc,
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// RegisterReq matches the server's expected payload for POST /hosts/register
type RegisterReq struct {
	HostID  string `json:"host_id"`
	Address string `json:"address,omitempty"`
}

// PingReq matches the server's expected payload for POST /hosts/ping
type PingReq struct {
	HostID string `json:"host_id"`
}

// Register calls POST /hosts/register.
// It is best-effort; the caller should decide what to do on error.
func (c *Client) Register(ctx context.Context, hostID, address string) error {
	payload := RegisterReq{
		HostID:  hostID,
		Address: address,
	}

	body, err := json.Marshal(payload)

	if err != nil {
		return fmt.Errorf("marshal register body: %w", err)
	}

	url := c.baseURL + "/hosts/register"
	req, err := retryablehttp.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))

	if err != nil {
		return fmt.Errorf("create register request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "pulse")

	resp, err := c.c.Do(req)

	if err != nil {
		return fmt.Errorf("register request failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	return fmt.Errorf("register returned status %d", resp.StatusCode)
}

// Ping calls POST /hosts/ping.
func (c *Client) Ping(ctx context.Context, hostID string) error {
	payload := PingReq{HostID: hostID}
	body, err := json.Marshal(payload)

	if err != nil {
		return fmt.Errorf("marshal ping body: %w", err)
	}

	url := c.baseURL + "/hosts/ping"
	req, err := retryablehttp.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))

	if err != nil {
		return fmt.Errorf("create ping request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "pulse")

	resp, err := c.c.Do(req)

	if err != nil {
		return fmt.Errorf("ping request failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	return fmt.Errorf("ping returned status %d", resp.StatusCode)
}
