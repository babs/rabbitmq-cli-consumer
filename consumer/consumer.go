package consumer

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/babs/rabbitmq-cli-consumer/delivery"
	"github.com/babs/rabbitmq-cli-consumer/processor"
	amqp "github.com/rabbitmq/amqp091-go"
	"log/slog"
)

type Consumer struct {
	Connection       Connection
	Channel          Channel
	Queue            string
	Tag              string
	Processor        processor.Processor
	Log              *slog.Logger
	canceled         atomic.Bool
	processedMessage int
	MessageCount     int
}

// New creates a new consumer instance. The setup of the amqp connection and channel is expected to be done by the
// calling code.
func New(conn Connection, ch Channel, p processor.Processor, l *slog.Logger) *Consumer {
	return &Consumer{
		Connection:   conn,
		Channel:      ch,
		Processor:    p,
		Log:          l,
		MessageCount: -1, // No limit.
	}
}

// NewFromConfig creates a new consumer instance. The setup of the amqp connection and channel is done according to the
// configuration.
func NewFromConfig(cfg Config, p processor.Processor, l *slog.Logger) (*Consumer, error) {
	l.Info("Connecting RabbitMQ...")
	conn, err := amqp.Dial(cfg.AmqpUrl())
	if nil != err {
		return nil, fmt.Errorf("failed connecting RabbitMQ: %w", err)
	}
	l.Info("Connected.")

	l.Info("Opening channel...")
	ch, err := conn.Channel()
	if nil != err {
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}
	l.Info("Done.")

	if err := Setup(cfg, ch, l); err != nil {
		return nil, err
	}

	return &Consumer{
		Connection:   conn,
		Channel:      ch,
		Queue:        cfg.QueueName(),
		Tag:          cfg.ConsumerTag(),
		Processor:    p,
		Log:          l,
		MessageCount: cfg.MessageLimitCount(),
	}, nil
}

// Consume subscribes itself to the message queue and starts consuming messages.
func (c *Consumer) Consume(ctx context.Context) error {
	c.Log.Info("Registering consumer... ")
	msgs, err := c.Channel.Consume(c.Queue, c.Tag, false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to register a consumer: %w", err)
	}

	c.Log.Info("Succeeded registering consumer.")
	c.Log.Info("Waiting for messages...")

	remoteClose := make(chan *amqp.Error)
	c.Channel.NotifyClose(remoteClose)

	done := make(chan error, 1)
	go c.consume(msgs, done)

	select {
	case err := <-remoteClose:
		if err == nil {
			// The channel got closed without giving a reason.
			return amqp.ErrClosed
		}
		return err

	case <-ctx.Done():
		c.canceled.Store(true)
		err := c.Channel.Cancel(c.Tag, false)
		if err == nil {
			err = <-done
		}
		return err

	case err := <-done:
		return err
	}
}

func (c *Consumer) consume(msgs <-chan amqp.Delivery, done chan error) {
	if c.limitReached() {
		done <- nil
		return
	}

	for m := range msgs {
		c.processedMessage++
		d := delivery.New(m)
		if c.canceled.Load() {
			if err := d.Nack(true); err != nil {
				done <- processor.NewAcknowledgmentError(err)
				return
			}
			continue
		}
		if err := c.checkError(c.Processor.Process(d)); err != nil {
			done <- err
			return
		}
		// Check right after processing. Waiting for the next message could block forever on an empty queue.
		if c.limitReached() {
			break
		}
	}
	done <- nil
}

// limitReached checks if the configured number of messages got processed. A limit of -1 means no limit.
func (c *Consumer) limitReached() bool {
	return c.MessageCount != -1 && c.processedMessage >= c.MessageCount
}

func (c *Consumer) checkError(err error) error {
	if _, ok := errors.AsType[*processor.CreateCommandError](err); ok {
		c.Log.Error(err.Error())
		return nil
	}

	return err
}

// Close tears the connection down, taking the channel with it.
func (c *Consumer) Close() error {
	if c.Connection == nil {
		return nil
	}
	return c.Connection.Close()
}
