package acknowledger_test

import (
	"testing"

	"github.com/babs/rabbitmq-cli-consumer/acknowledger"
	"github.com/babs/rabbitmq-cli-consumer/config"
	"github.com/stretchr/testify/assert"
)

// TestNewFromConfig_QuorumQueue ensures failed messages count towards the delivery limit of a quorum queue.
func TestNewFromConfig_QuorumQueue(t *testing.T) {
	cfg, err := config.CreateFromString("[queuesettings]\ntype = quorum")
	assert.NoError(t, err)
	d := new(TestDelivery)
	d.On("Reject", true).Return(nil).Once()

	assert.NoError(t, acknowledger.NewFromConfig(cfg).Ack(d, 1))
	d.AssertExpectations(t)
}
