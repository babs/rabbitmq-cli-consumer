package main_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/babs/rabbitmq-cli-consumer"
	"github.com/babs/rabbitmq-cli-consumer/consumer"
	"github.com/babs/rabbitmq-cli-consumer/internal/logtest"
	"github.com/babs/rabbitmq-cli-consumer/processor"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

// idleChannel is a channel without any messages.
type idleChannel struct {
	consumer.Channel
	started chan struct{}
	msgs    chan amqp.Delivery
}

func (c *idleChannel) Consume(string, string, bool, bool, bool, bool, amqp.Table) (<-chan amqp.Delivery, error) {
	close(c.started)

	return c.msgs, nil
}

func (c *idleChannel) NotifyClose(receiver chan *amqp.Error) chan *amqp.Error { return receiver }

func (c *idleChannel) Cancel(string, bool) error {
	close(c.msgs)

	return nil
}

// assertGracefulStop ensures the consumer ends without an error after calling interrupt.
func assertGracefulStop(t *testing.T, ctx context.Context, interrupt func()) {
	t.Helper()
	ch := &idleChannel{started: make(chan struct{}), msgs: make(chan amqp.Delivery)}
	l := logtest.New()
	done := make(chan error, 1)
	go func() {
		done <- main.Consume(ctx, consumer.New(nil, ch, nil, l.Logger), l.Logger)
	}()
	<-ch.started
	interrupt()

	select {
	case err := <-done:
		assert.NoError(t, err)
		assert.Contains(t, l.String(), "Cancel consumption of messages.")
	case <-time.After(5 * time.Second):
		t.Fatal("consumer did not stop")
	}
}

func TestConsume_Cancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	assertGracefulStop(t, ctx, cancel)
}

func TestCheckConsumeError(t *testing.T) {
	closed := &amqp.Error{Code: amqp.ConnectionForced, Reason: "shutdown"}
	for _, test := range []struct {
		name string
		err  error
		code int
	}{
		{"connection closed", closed, 10},
		{"connection closed wrapped", fmt.Errorf("wrapped: %w", closed), 10},
		{"acknowledgment", processor.NewAcknowledgmentError(errors.New("error")), 11},
	} {
		t.Run(test.name, func(t *testing.T) {
			exitErr, ok := errors.AsType[cli.ExitCoder](main.CheckConsumeError(test.err))
			if assert.True(t, ok) {
				assert.Equal(t, test.code, exitErr.ExitCode())
			}
		})
	}

	other := &amqp.Error{Code: amqp.NotFound, Reason: "no queue"}
	assert.Equal(t, error(other), main.CheckConsumeError(other))
	assert.NoError(t, main.CheckConsumeError(nil))
}
