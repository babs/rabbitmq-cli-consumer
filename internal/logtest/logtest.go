// Package logtest provides a logger recording its output for the use in tests.
package logtest

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
)

// Logger is a slog.Logger recording all messages, each prefixed with its level.
type Logger struct {
	*slog.Logger
	h *handler
}

// New creates a new Logger.
func New() *Logger {
	h := &handler{}

	return &Logger{Logger: slog.New(h), h: h}
}

// Discard creates a logger dropping all messages.
func Discard() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// String returns the recorded messages.
func (l *Logger) String() string {
	l.h.mu.Lock()
	defer l.h.mu.Unlock()

	return l.h.buf.String()
}

type handler struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (h *handler) Enabled(context.Context, slog.Level) bool { return true }

func (h *handler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := fmt.Fprintf(&h.buf, "%s %s\n", r.Level, strings.TrimSuffix(r.Message, "\n"))

	return err
}

func (h *handler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *handler) WithGroup(string) slog.Handler { return h }
