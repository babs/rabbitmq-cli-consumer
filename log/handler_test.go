package log

import (
	"bytes"
	stdlog "log"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func newTestLogger(flags int) (*slog.Logger, *bytes.Buffer, *bytes.Buffer) {
	info, err := &bytes.Buffer{}, &bytes.Buffer{}

	return slog.New(newHandler(stdlog.New(info, "", flags), stdlog.New(err, "", flags))), info, err
}

// TestHandler ensures the established format of the log files is preserved.
func TestHandler(t *testing.T) {
	l, info, err := newTestLogger(0)
	l.Debug("hidden")
	l.Info("Waiting for messages...")
	l.Warn("careful")
	l.Error("Error: exit status 1\n")
	assert.Equal(t, "Waiting for messages...\ncareful\n", info.String())
	assert.Equal(t, "Error: exit status 1\n", err.String())
}

func TestHandler_DateTime(t *testing.T) {
	l, info, _ := newTestLogger(stdlog.LstdFlags)
	l.Info("Connected.")
	assert.Regexp(t, `^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2} Connected\.\n$`, info.String())
}

func TestHandler_Attributes(t *testing.T) {
	l, info, _ := newTestLogger(0)
	l.With("queue", "my queue").WithGroup("exec").Info("Done.", "code", 3)
	l.Info("Done.")
	assert.Equal(t, "Done. queue=\"my queue\" exec.code=3\nDone.\n", info.String())
}
