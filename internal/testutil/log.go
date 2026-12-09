package testutil

import (
	"io"
	"log/slog"
)

// TestLogger returns a slog that discards output, for tests that
// need a logger but shouldn't spam the console.
func TestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
