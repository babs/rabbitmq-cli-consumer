package log

import (
	"bytes"
	"context"
	stdlog "log"
	"log/slog"
	"strings"
	"sync"
)

// handler is a slog.Handler writing plain text lines, errors to one logger and everything else to another. The line
// consists of the date and time, depending on the flags of the logger, and the message followed by its attributes.
type handler struct {
	info *stdlog.Logger
	err  *stdlog.Logger

	// attrs formats the attributes of a record by writing them to buf.
	attrs slog.Handler
	buf   *bytes.Buffer
	mu    *sync.Mutex
}

func newHandler(info, err *stdlog.Logger) *handler {
	buf := &bytes.Buffer{}

	return &handler{
		info: info,
		err:  err,
		attrs: slog.NewTextHandler(buf, &slog.HandlerOptions{
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if len(groups) == 0 && (a.Key == slog.TimeKey || a.Key == slog.LevelKey || a.Key == slog.MessageKey) {
					return slog.Attr{}
				}
				return a
			},
		}),
		buf: buf,
		mu:  &sync.Mutex{},
	}
}

// Enabled is part of slog.Handler.
func (h *handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelInfo
}

// Handle is part of slog.Handler.
func (h *handler) Handle(ctx context.Context, r slog.Record) error {
	attrs, err := h.format(ctx, r)
	if err != nil {
		return err
	}

	line := r.Message
	if attrs != "" {
		line = strings.TrimSuffix(line, "\n") + " " + attrs
	}

	l := h.info
	if r.Level >= slog.LevelError {
		l = h.err
	}

	return l.Output(0, line)
}

func (h *handler) format(ctx context.Context, r slog.Record) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.buf.Reset()
	if err := h.attrs.Handle(ctx, r); err != nil {
		return "", err
	}

	return strings.TrimSpace(h.buf.String()), nil
}

// WithAttrs is part of slog.Handler.
func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	c := *h
	c.attrs = h.attrs.WithAttrs(attrs)

	return &c
}

// WithGroup is part of slog.Handler.
func (h *handler) WithGroup(name string) slog.Handler {
	c := *h
	c.attrs = h.attrs.WithGroup(name)

	return &c
}
