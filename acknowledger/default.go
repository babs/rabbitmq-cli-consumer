package acknowledger

import "github.com/babs/rabbitmq-cli-consumer/delivery"

// Default is an Acknowledger implementation using a configurable default behaviour for script errors.
type Default struct {
	OnFailure int
}

// Ack acknowledges the message on success or negatively acknowledges or rejects the message according to the configured
// on error behaviour.
func (a Default) Ack(d delivery.Delivery, code int) error {
	if code == exitAck {
		return d.Ack()
	}
	switch a.OnFailure {
	case exitReject:
		return d.Reject(false)
	case exitRejectRequeue:
		return d.Reject(true)
	case exitNack:
		return d.Nack(false)
	case exitNackRequeue:
		return d.Nack(true)
	default:
		return d.Nack(true)
	}
}
