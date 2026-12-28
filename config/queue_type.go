package config

import (
	"errors"
	"fmt"
)

// Queue types known by RabbitMQ and supported by the consumer.
const (
	QueueTypeClassic = "classic"
	QueueTypeQuorum  = "quorum"
)

// onFailureRejectRequeue is the acknowledgment method to reject and re-queue a message.
const onFailureRejectRequeue = 4

// QueueType returns the type of the queue or an empty string if the server should decide.
func (c Config) QueueType() string {
	return c.QueueSettings.Type
}

// HasDeliveryLimit checks if a delivery limit is configured.
func (c Config) HasDeliveryLimit() bool {
	return c.QueueSettings.DeliveryLimit != 0
}

// DeliveryLimit returns how often the delivery of a message can fail before it is dead lettered or dropped.
func (c Config) DeliveryLimit() int32 {
	return int32(c.QueueSettings.DeliveryLimit)
}

// OnFailure returns the acknowledgment method used when the executable fails.
//
// Since RabbitMQ 4.3, only rejected messages count towards the delivery limit of a quorum queue. A negative
// acknowledgment, which is the default for all other queues, would re-queue a failing message forever.
func (c Config) OnFailure() int {
	if c.RabbitMq.Onfailure == 0 && c.QueueType() == QueueTypeQuorum {
		return onFailureRejectRequeue
	}

	return c.RabbitMq.Onfailure
}

// Validate checks the queue settings for combinations known to be refused by RabbitMQ.
func (c Config) Validate() error {
	switch c.QueueType() {
	case "", QueueTypeClassic, QueueTypeQuorum:
	default:
		return fmt.Errorf("unknown queue type %q: must be %q or %q", c.QueueType(), QueueTypeClassic, QueueTypeQuorum)
	}

	// The remaining settings are only used to declare the queue.
	if !c.MustDeclareQueue() {
		return nil
	}

	if c.QueueType() != QueueTypeQuorum {
		if c.HasDeliveryLimit() {
			return errors.New("a delivery limit requires a quorum queue")
		}

		return nil
	}

	if !c.QueueIsDurable() || c.QueueIsExclusive() || c.QueueIsAutoDelete() {
		return errors.New("a quorum queue must be durable and can neither be exclusive nor auto deleted")
	}
	if c.HasPriority() {
		return errors.New("a quorum queue does not support the priority setting: priorities are always enabled")
	}

	return nil
}
