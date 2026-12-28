package log

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"syscall"
	"testing"

	"github.com/babs/rabbitmq-cli-consumer/config"
	"github.com/stretchr/testify/assert"
)

var createLoggerTests = []struct {
	name                string
	verbose             bool
	file                string
	expectFileContent   string
	expectBufferContent string
}{
	{"default", false, "default", "default", ""},
	{"verbose", true, "verbose", "verbose", "verbose"},
	{"noFile", true, "", "", "noFile"},
}

func TestCreateLoggerWriter(t *testing.T) {
	for _, test := range createLoggerTests {
		t.Run(test.name, func(t *testing.T) {
			w, f, buf, err := createWriter(test.file, test.verbose)
			if err != nil {
				t.Error(err)
			}
			defer func() { _ = f.Close() }()
			defer syscall.Unlink(f.Name())

			w.Write([]byte(test.name))

			b, err := io.ReadAll(f)
			if err != nil {
				t.Errorf("failed to read log output: %v", err)
			}

			assert.Equal(t, test.expectFileContent, string(b))
			assert.Equal(t, test.expectBufferContent, buf.String())
		})
	}
}

// errEmptyName is the platform specific error for opening a file without a name.
var _, errEmptyName = os.OpenFile("", os.O_RDWR|os.O_APPEND|os.O_CREATE, 0660)

var loggersTests = []struct {
	name   string
	config string
	err    error
	flag   int
}{
	{
		"noErrorFile",
		"",
		fmt.Errorf("failed creating error log: %w", errEmptyName),
		log.Ldate | log.Ltime,
	},
	{
		"noOutFile",
		`[logs]
error = ./error.log
`,
		fmt.Errorf("failed creating info log: %w", errEmptyName),
		log.Ldate | log.Ltime,
	},
	{
		"success",
		`[logs]
error = ./error.log
info = ./info.log
`,
		nil,
		log.Ldate | log.Ltime,
	},
	{
		"noLogFiles",
		`[logs]
verbose = On
`,
		nil,
		log.Ldate | log.Ltime,
	},
	{
		"noDateTime",
		`[logs]
error = ./error.log
info = ./info.log
nodatetime = On
`,
		nil,
		0,
	},
	{
		"noLogFilesNoDateTime",
		`[logs]
verbose = On
nodatetime = On
`,
		nil,
		0,
	},
}

func TestLoggers(t *testing.T) {
	for _, test := range loggersTests {
		t.Run(test.name, func(t *testing.T) {
			cfg, _ := config.CreateFromString(test.config)
			l, _, _, err := NewFromConfig(cfg)
			assert.Equal(t, test.err, err)
			if l != nil {
				h := l.Handler().(*handler)
				assert.Equal(t, test.flag, h.info.Flags())
				assert.Equal(t, test.flag, h.err.Flags())
			}
		})
	}
}

func createWriter(name string, verbose bool) (io.Writer, *os.File, *bytes.Buffer, error) {
	buf := &bytes.Buffer{}

	f, err := os.CreateTemp("", name)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to create temp file: %v", err)
	}

	if len(name) > 0 {
		name = f.Name()
	}

	w, err := newWriter(name, verbose, buf)

	return w, f, buf, err
}
