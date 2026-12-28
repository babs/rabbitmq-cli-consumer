package processor

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/babs/rabbitmq-cli-consumer/internal/logtest"
	"github.com/stretchr/testify/assert"
)

// TestProcess_ClosesExtraFiles ensures no file descriptor is leaked for a processed message.
func TestProcess_ClosesExtraFiles(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	cmd := testCommand("exit", true, "0")
	cmd.ExtraFiles = []*os.File{r}

	a, b, d := new(TestAcknowledger), new(TestBuilder), newTestDelivery()
	b.On("GetCommand", properties, info, []byte("body")).Return(cmd, nil)
	// Passing extra files is not supported on Windows, so the exit code differs.
	a.On("Ack", d, 0).Maybe().Return(nil)
	a.On("Ack", d, 1).Maybe().Return(nil)

	assert.NoError(t, New(b, a, logtest.Discard()).Process(d))
	assert.ErrorIs(t, r.Close(), os.ErrClosed)
}

// TestProcess_NackError ensures a failure to put a message back is reported if the command can not be created.
func TestProcess_NackError(t *testing.T) {
	var cmd *exec.Cmd
	b, d := new(TestBuilder), newTestDelivery()
	b.On("GetCommand", properties, info, []byte("body")).Return(cmd, errors.New("invalid"))
	d.On("Nack", true).Return(errors.New("channel closed"))

	err := New(b, new(TestAcknowledger), logtest.Discard()).Process(d)
	assert.IsType(t, &AcknowledgmentError{}, err)
}

func newTestDelivery() *TestDelivery {
	d := new(TestDelivery)
	d.On("Body").Return([]byte("body"))
	d.On("Properties").Return(properties)
	d.On("Info").Return(info)

	return d
}
