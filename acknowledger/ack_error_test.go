package acknowledger_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/babs/rabbitmq-cli-consumer/acknowledger"
	"github.com/stretchr/testify/assert"
)

// TestAckError ensures a failed acknowledgment is reported to the caller.
func TestAckError(t *testing.T) {
	ackErr := errors.New("channel closed")
	newDelivery := func() *TestDelivery {
		d := new(TestDelivery)
		for _, requeue := range []bool{true, false} {
			d.On("Nack", requeue).Return(ackErr)
			d.On("Reject", requeue).Return(ackErr)
		}
		d.On("Ack").Return(ackErr)

		return d
	}

	for _, code := range []int{0, 3, 4, 5, 6, 42} {
		t.Run(fmt.Sprintf("strict %d", code), func(t *testing.T) {
			assert.ErrorIs(t, acknowledger.New(true, 0).Ack(newDelivery(), code), ackErr)
		})
	}

	t.Run("default success", func(t *testing.T) {
		assert.ErrorIs(t, acknowledger.New(false, 0).Ack(newDelivery(), 0), ackErr)
	})
	for _, onFailure := range []int{0, 3, 4, 5, 6} {
		t.Run(fmt.Sprintf("default failure %d", onFailure), func(t *testing.T) {
			assert.ErrorIs(t, acknowledger.New(false, onFailure).Ack(newDelivery(), 1), ackErr)
		})
	}
}
