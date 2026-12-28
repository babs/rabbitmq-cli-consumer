package acknowledger

import (
	"errors"
	"fmt"

	"github.com/babs/rabbitmq-cli-consumer/delivery"
)

// Strict is an Acknowledger implementation strictly using the scripts exit code.
type Strict struct{}

// Ack acknowledges the message on success or negatively acknowledges or rejects the message according to the scripts
// exit code. It is an error if the script does not exit with one of the predefined exit codes.
func (a Strict) Ack(d delivery.Delivery, code int) error {
	switch code {
	case exitAck:
		return d.Ack()
	case exitReject:
		return d.Reject(false)
	case exitRejectRequeue:
		return d.Reject(true)
	case exitNack:
		return d.Nack(false)
	case exitNackRequeue:
		return d.Nack(true)
	default:
		err := fmt.Errorf("unexpected exit code %v", code)
		if nackErr := d.Nack(true); nackErr != nil {
			return errors.Join(err, nackErr)
		}
		return err
	}
}
