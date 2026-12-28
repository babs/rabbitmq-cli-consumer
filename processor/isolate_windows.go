package processor

import (
	"os/exec"
	"syscall"
)

// isolate runs the command in its own process group. Otherwise, pressing Ctrl+C in a terminal would not only stop the
// consumer but also kill the command while it is processing a message.
func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}
