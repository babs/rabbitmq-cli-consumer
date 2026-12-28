package consumer_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/babs/rabbitmq-cli-consumer/consumer"
	"github.com/babs/rabbitmq-cli-consumer/internal/logtest"
	"github.com/babs/rabbitmq-cli-consumer/processor"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// TestConsumer_MessageLimit ensures the consumer ends after the last message without waiting for another one.
func TestConsumer_MessageLimit(t *testing.T) {
	for _, test := range []struct {
		name                       string
		limit, available, expected int
	}{
		{"none", 0, 1, 0},
		{"queue empty afterwards", 2, 2, 2},
		{"more messages available", 2, 3, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			// The channel stays open like the one of an idle queue.
			msgs := make(chan amqp.Delivery, test.available)
			for i := 0; i < test.available; i++ {
				msgs <- amqp.Delivery{DeliveryTag: uint64(i + 1)}
			}
			ch := new(TestChannel)
			ch.On("Consume", "", "", false, false, false, false, nilAmqpTable).Return(msgs, nil)
			p := new(TestProcessor)
			p.On("Process", mock.Anything).Return(nil)
			c := consumer.New(nil, ch, p, logtest.Discard())
			c.MessageCount = test.limit

			done := make(chan error, 1)
			go func() { done <- c.Consume(context.Background()) }()
			select {
			case err := <-done:
				assert.NoError(t, err)
				p.AssertNumberOfCalls(t, "Process", test.expected)
			case <-time.After(2 * time.Second):
				t.Fatal("consumer is still waiting for messages")
			}
		})
	}
}

// TestConsumer_CancelNackError ensures a failure to put back a message during shutdown is reported.
func TestConsumer_CancelNackError(t *testing.T) {
	a := new(TestAmqpAcknowledger)
	a.On("Nack", uint64(1), true, true).Return(errors.New("channel closed"))
	msgs := make(chan amqp.Delivery, 1)
	ch := new(TestChannel)
	ch.On("Consume", "", "", false, false, false, false, nilAmqpTable).Return(msgs, nil)
	ch.On("Cancel", "", false).Return(nil).Run(func(mock.Arguments) {
		msgs <- amqp.Delivery{Acknowledger: a, DeliveryTag: 1}
		close(msgs)
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := consumer.New(nil, ch, new(TestProcessor), logtest.Discard()).Consume(ctx)
	assert.IsType(t, &processor.AcknowledgmentError{}, err)
}

// TestConsumer_ClosedWithoutReason ensures an unexpected end of the channel is reported as an error.
func TestConsumer_ClosedWithoutReason(t *testing.T) {
	ch := &closingChannel{}
	ch.On("Consume", "", "", false, false, false, false, nilAmqpTable).Return(make(chan amqp.Delivery), nil)

	err := consumer.New(nil, ch, new(TestProcessor), logtest.Discard()).Consume(context.Background())
	assert.ErrorIs(t, err, amqp.ErrClosed)
}

type closingChannel struct {
	TestChannel
}

func (c *closingChannel) NotifyClose(receiver chan *amqp.Error) chan *amqp.Error {
	close(receiver)

	return receiver
}
