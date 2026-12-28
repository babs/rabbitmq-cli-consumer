//go:build unix

package main_test

import (
	"context"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConsume_Signal(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			assertGracefulStop(t, context.Background(), func() {
				assert.NoError(t, syscall.Kill(syscall.Getpid(), sig))
			})
		})
	}
}
