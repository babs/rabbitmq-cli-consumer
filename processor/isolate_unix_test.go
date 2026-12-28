//go:build unix

package processor

import (
	"syscall"
	"testing"

	"github.com/babs/rabbitmq-cli-consumer/internal/logtest"
	"github.com/stretchr/testify/assert"
)

// TestRun_ProcessGroup ensures Ctrl+C in a terminal does not reach the command.
func TestRun_ProcessGroup(t *testing.T) {
	cmd := testCommand("echo", true)
	p := processor{log: logtest.Discard(), cmd: cmd}
	assert.Equal(t, 0, p.run())
	assert.Equal(t, &syscall.SysProcAttr{Setpgid: true}, cmd.SysProcAttr)
}
