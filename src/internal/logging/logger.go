package logging

import (
	"io"
	"log/slog"
	"os"
)

// LevelCritical is a custom log level above Error, matching the server's CRITICAL level.
const LevelCritical = slog.Level(12)

// New returns a *slog.Logger configured to output JSON in a format compatible
// with the PulseHub server logger (pulsehub/src/logger).
//
// Output format (one JSON object per line on stdout):
//   {
//     "timestamp": "2026-05-28T21:12:00.123Z",
//     "level": "INFO",
//     "message": "starting pulse",
//     "server_url": "...",
//     "host_id": "...",
//     ...
//   }
//
// Key normalizations:
//   - "time"   → "timestamp"
//   - "msg"    → "message"
//   - Custom levels >= LevelCritical are emitted as "CRITICAL"
// New returns a *slog.Logger configured to output JSON in a format compatible
// with the PulseHub server logger. It writes to os.Stdout.
func New() *slog.Logger {
	return NewWithWriter(os.Stdout)
}

// NewWithWriter returns a logger that writes to the provided io.Writer.
// Use io.Discard in tests to suppress output, or a *bytes.Buffer to capture logs.
func NewWithWriter(w io.Writer) *slog.Logger {
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: slog.LevelInfo,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return a
			}

			switch a.Key {
			case slog.TimeKey:
				return slog.Attr{Key: "timestamp", Value: a.Value}

			case slog.MessageKey:
				return slog.Attr{Key: "message", Value: a.Value}

			case slog.LevelKey:
				level := a.Value.Any().(slog.Level)
				switch {
				case level >= LevelCritical:
					return slog.String("level", "CRITICAL")
				case level == slog.LevelError:
					return slog.String("level", "ERROR")
				case level == slog.LevelWarn:
					return slog.String("level", "WARN")
				case level == slog.LevelInfo:
					return slog.String("level", "INFO")
				case level == slog.LevelDebug:
					return slog.String("level", "DEBUG")
				default:
					return a
				}
			}

			return a
		},
	})

	return slog.New(handler)
}
