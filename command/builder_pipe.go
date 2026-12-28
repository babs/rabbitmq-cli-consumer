package command

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/babs/rabbitmq-cli-consumer/delivery"
)

// PipeBuilder is a Builder passing the message via STDIN and its metadata via file descriptor 3.
type PipeBuilder struct {
	base
	WithMetadata bool
}

// GetCommand is part of Builder.
func (b *PipeBuilder) GetCommand(p delivery.Properties, d delivery.Info, body []byte) (*exec.Cmd, error) {
	data, err := payload(b.WithMetadata, p, d, body)
	if err != nil {
		return nil, err
	}

	meta, err := json.Marshal(metadata{p, d})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal metadata: %w", err)
	}

	r, w, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create pipe: %w", err)
	}

	cmd := b.newCommand()
	cmd.Stdin = bytes.NewBuffer(data)
	cmd.ExtraFiles = []*os.File{r}

	// The pipe has a limited capacity. Write in the background as the command, which reads the data, is not started yet.
	go func() {
		defer func() { _ = w.Close() }()
		// Fails if the command ends without reading the metadata, which is fine.
		_, _ = w.Write(meta)
	}()

	return cmd, nil
}
