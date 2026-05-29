package logging

import (
	"bytes"
	"io"
	"testing"
)

func TestNewWithWriter_CapturesOutput(t *testing.T) {
	var buf bytes.Buffer
	logger := NewWithWriter(&buf)

	logger.Info("test message", "key", "value")

	output := buf.String()
	if !bytes.Contains([]byte(output), []byte(`"message":"test message"`)) {
		t.Errorf("expected log to contain message, got: %s", output)
	}
	if !bytes.Contains([]byte(output), []byte(`"key":"value"`)) {
		t.Errorf("expected log to contain attributes, got: %s", output)
	}
}

func TestNewWithWriter_Discard(t *testing.T) {
	// Just make sure it doesn't panic when writing to Discard
	logger := NewWithWriter(io.Discard)
	logger.Info("this should be discarded")
}
