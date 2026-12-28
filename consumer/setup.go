package consumer

import (
	"errors"
	"fmt"
	amqp "github.com/rabbitmq/amqp091-go"
	"log/slog"
)

// Setup configures queues, exchanges and bindings in between according to the configuration.
func Setup(cfg Config, ch Channel, l *slog.Logger) error {
	if err := setupQoS(cfg, ch, l); err != nil {
		return err
	}

	if cfg.MustDeclareQueue() {
		if err := declareQueue(cfg, ch, l); err != nil {
			return err
		}
	}

	// Empty Exchange name means default, no need to declare
	if cfg.HasExchange() {
		if err := declareExchange(cfg, ch, l); err != nil {
			return err
		}
	}

	return nil
}

func setupQoS(cfg Config, ch Channel, l *slog.Logger) error {
	l.Info("Setting QoS... ")
	if cfg.PrefetchIsGlobal() {
		l.Warn("The global prefetch setting is ignored. It is refused since RabbitMQ 4.3 and has no effect for a single consumer.")
	}
	if err := ch.Qos(cfg.PrefetchCount(), 0, false); err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}
	l.Info("Succeeded setting QoS.")
	return nil
}

func declareQueue(cfg Config, ch Channel, l *slog.Logger) error {
	l.Info(fmt.Sprintf("Declaring queue \"%s\"...", cfg.QueueName()))
	if !cfg.QueueIsDurable() && !cfg.QueueIsExclusive() {
		l.Warn("Queues which are neither durable nor exclusive are refused by default since RabbitMQ 4.3.")
	}
	_, err := ch.QueueDeclare(
		cfg.QueueName(),         // Queue name
		cfg.QueueIsDurable(),    // durable
		cfg.QueueIsAutoDelete(), // autoDelete
		cfg.QueueIsExclusive(),  // exclusive
		cfg.QueueIsNoWait(),     // noWait
		queueArgs(cfg),          // arguments
	)
	if nil != err {
		if amqpErr, ok := errors.AsType[*amqp.Error](err); ok && amqpErr.Code == amqp.PreconditionFailed {
			l.Error("Queue already declared with conflicting settings. You might want to use --no-declare.")
		}
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	return nil
}

func declareExchange(cfg Config, ch Channel, l *slog.Logger) error {
	l.Info(fmt.Sprintf("Declaring exchange \"%s\"...", cfg.ExchangeName()))
	if err := ch.ExchangeDeclare(
		cfg.ExchangeName(),
		cfg.ExchangeType(),
		cfg.ExchangeIsDurable(),
		cfg.ExchangeIsAutoDelete(),
		false,
		false,
		amqp.Table{},
	); nil != err {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Bind queue
	l.Info(fmt.Sprintf("Binding queue \"%s\" to exchange \"%s\"...", cfg.QueueName(), cfg.ExchangeName()))
	for _, routingKey := range cfg.RoutingKeys() {
		if err := ch.QueueBind(
			cfg.QueueName(),
			routingKey,
			cfg.ExchangeName(),
			false,
			nil,
		); err != nil {
			return fmt.Errorf("failed to bind queue to exchange: %w", err)
		}
	}

	return nil
}

func queueArgs(cfg Config) amqp.Table {

	args := make(amqp.Table)

	if cfg.QueueType() != "" {
		args["x-queue-type"] = cfg.QueueType()
	}

	if cfg.HasDeliveryLimit() {
		args["x-delivery-limit"] = cfg.DeliveryLimit()
	}

	if cfg.HasMessageTTL() {
		args["x-message-ttl"] = cfg.MessageTTL()
	}

	if cfg.HasDeadLetterExchange() {
		args["x-dead-letter-exchange"] = cfg.DeadLetterExchange()

		if cfg.HasDeadLetterRouting() {
			args["x-dead-letter-routing-key"] = cfg.DeadLetterRoutingKey()
		}
	}

	if cfg.HasPriority() {
		args["x-max-priority"] = cfg.Priority()
	}

	return args
}
