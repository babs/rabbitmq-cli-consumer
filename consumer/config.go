package consumer

// Config defines the interface to present configurations to the consumer.
type Config interface {
	AmqpUrl() string
	ConsumerTag() string
	DeadLetterExchange() string
	DeadLetterRoutingKey() string
	DeliveryLimit() int32
	ExchangeIsAutoDelete() bool
	ExchangeIsDurable() bool
	ExchangeName() string
	ExchangeType() string
	HasDeadLetterExchange() bool
	HasDeadLetterRouting() bool
	HasDeliveryLimit() bool
	HasExchange() bool
	HasMessageTTL() bool
	HasPriority() bool
	MessageTTL() int32
	MustDeclareQueue() bool
	PrefetchCount() int
	PrefetchIsGlobal() bool
	MessageLimitCount() int
	Priority() int32
	QueueName() string
	QueueType() string
	RoutingKeys() []string
	QueueIsDurable() bool
	QueueIsExclusive() bool
	QueueIsAutoDelete() bool
	QueueIsNoWait() bool
}
