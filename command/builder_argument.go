package command

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"io"
	"os/exec"

	"github.com/babs/rabbitmq-cli-consumer/delivery"
)

// ArgumentBuilder is a Builder passing the message as the last argument, base64 encoded and optionally compressed.
type ArgumentBuilder struct {
	base
	Compressed   bool
	WithMetadata bool
}

// GetCommand is part of Builder.
func (b *ArgumentBuilder) GetCommand(p delivery.Properties, d delivery.Info, body []byte) (*exec.Cmd, error) {
	data, err := payload(b.WithMetadata, p, d, body)
	if err != nil {
		return nil, err
	}

	arg, err := b.encode(data)
	if err != nil {
		return nil, err
	}

	return b.newCommand(arg), nil
}

func (b *ArgumentBuilder) encode(data []byte) (string, error) {
	if b.Compressed {
		buf := &bytes.Buffer{}
		if err := compress(buf, data); err != nil {
			return "", fmt.Errorf("failed to compress payload: %w", err)
		}
		data = buf.Bytes()
		b.log.Info("Compressed message")
	}

	return base64.StdEncoding.EncodeToString(data), nil
}

func compress(w io.Writer, data []byte) error {
	zw, err := zlib.NewWriterLevel(w, zlib.BestCompression)
	if err != nil {
		return err
	}
	if _, err := zw.Write(data); err != nil {
		return err
	}

	return zw.Close()
}
