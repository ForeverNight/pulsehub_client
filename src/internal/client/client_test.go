package client

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

// roundTripFunc lets us create a fake http.RoundTripper for pure unit tests.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestClient_Register_Success(t *testing.T) {
	var capturedBody RegisterReq

	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/hosts/register" {
			t.Errorf("unexpected path: %s", req.URL.Path)
		}
		if err := json.NewDecoder(req.Body).Decode(&capturedBody); err != nil {
			t.Fatalf("failed to decode body: %v", err)
		}

		return &http.Response{StatusCode: 200}, nil
	})

	httpClient := &http.Client{Transport: rt}
	c := New("http://example.com", WithHTTPClient(httpClient))

	err := c.Register(context.Background(), "my-host", "10.0.0.1")
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}

	if capturedBody.HostID != "my-host" {
		t.Errorf("sent HostID = %s, want my-host", capturedBody.HostID)
	}
	if capturedBody.Address != "10.0.0.1" {
		t.Errorf("sent Address = %s, want 10.0.0.1", capturedBody.Address)
	}
}

func TestClient_Ping_Error(t *testing.T) {
	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 500}, nil
	})

	httpClient := &http.Client{Transport: rt}
	c := New("http://example.com", WithHTTPClient(httpClient))

	err := c.Ping(context.Background(), "my-host")
	if err == nil {
		t.Fatal("expected error on 500 response")
	}
}

func TestClient_UsesCorrectUserAgent(t *testing.T) {
	var ua string

	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		ua = req.Header.Get("User-Agent")
		return &http.Response{StatusCode: 200}, nil
	})

	httpClient := &http.Client{Transport: rt}
	c := New("http://example.com", WithHTTPClient(httpClient))

	_ = c.Ping(context.Background(), "host")
	if ua != "pulse" {
		t.Errorf("User-Agent = %s, want 'pulse'", ua)
	}
}

// Example of testing with a real test server (slightly more integration-y but still useful)
func TestClient_WithRealTestServer(t *testing.T) {
	// This is acceptable in unit tests when you want to test the full request/response cycle.
	// For stricter isolation, prefer the RoundTripper approach above.
}
