package command

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"slices"

	"github.com/babs/rabbitmq-cli-consumer/delivery"
)

// base implements the parts common to all builders.
type base struct {
	log          *slog.Logger
	outputWriter io.Writer
	errorWriter  io.Writer
	cmd          string
	args         []string
	capture      bool
}

// metadata is the JSON representation of everything but the body of a message.
type metadata struct {
	Properties   delivery.Properties `json:"properties"`
	DeliveryInfo delivery.Info       `json:"delivery_info"`
}

// message is the JSON representation of a message.
type message struct {
	metadata
	Body string `json:"body"`
}

// SetLogger is part of Builder.
func (b *base) SetLogger(l *slog.Logger) {
	b.log = l
}

// SetOutputWriter is part of Builder.
func (b *base) SetOutputWriter(w io.Writer) {
	b.outputWriter = w
}

// SetErrorWriter is part of Builder.
func (b *base) SetErrorWriter(w io.Writer) {
	b.errorWriter = w
}

// SetCaptureOutput is part of Builder.
func (b *base) SetCaptureOutput(capture bool) {
	b.capture = capture
}

// SetCommand is part of Builder.
func (b *base) SetCommand(cmd string) error {
	name, args, err := splitCommand(cmd)
	if err != nil {
		return err
	}

	b.cmd = name
	b.args = args

	return nil
}

// newCommand creates the command with the given arguments added to the configured ones.
func (b *base) newCommand(args ...string) *exec.Cmd {
	cmd := exec.Command(b.cmd, slices.Concat(b.args, args)...)
	cmd.Env = os.Environ()

	if b.capture {
		cmd.Stdout = b.outputWriter
		cmd.Stderr = b.errorWriter
	}

	return cmd
}

// payload returns the data passed to the command: the plain body or, if requested, the whole message as JSON.
func payload(withMetadata bool, p delivery.Properties, d delivery.Info, body []byte) ([]byte, error) {
	if !withMetadata {
		return body, nil
	}

	data, err := json.Marshal(message{metadata{p, d}, string(body)})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	return data, nil
}
