package config_test

import (
	"testing"

	"github.com/babs/rabbitmq-cli-consumer/config"
	"github.com/stretchr/testify/assert"
)

func parse(t *testing.T, data string) *config.Config {
	t.Helper()
	cfg, err := config.CreateFromString(data)
	if err != nil {
		t.Fatalf("failed to parse config: %v", err)
	}

	return cfg
}

func TestValidate(t *testing.T) {
	const quorumErr = "a quorum queue must be durable and can neither be exclusive nor auto deleted"
	for _, test := range []struct {
		name, settings, err string
	}{
		{"default", "", ""},
		{"classic", "type = classic\npriority = 10", ""},
		{"quorum", "type = quorum\ndeliverylimit = 5", ""},
		{"unlimited", "type = quorum\ndeliverylimit = -1", ""},
		{"unknown", "type = foo", `unknown queue type "foo": must be "classic" or "quorum"`},
		{"limit without quorum", "deliverylimit = 5", "a delivery limit requires a quorum queue"},
		{"quorum transient", "type = quorum\ndurable = false", quorumErr},
		{"quorum exclusive", "type = quorum\nexclusive = true", quorumErr},
		{"quorum autodelete", "type = quorum\nautodelete = true", quorumErr},
		{"quorum priority", "type = quorum\npriority = 10", "a quorum queue does not support the priority setting: priorities are always enabled"},
		{"not declared", "type = quorum\npriority = 10\nnodeclare = true", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := parse(t, "[queuesettings]\n"+test.settings).Validate()
			if test.err == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, test.err)
			}
		})
	}
}

func TestOnFailure(t *testing.T) {
	for _, test := range []struct {
		name, data string
		want       int
	}{
		{"default", "", 0},
		{"classic", "[queuesettings]\ntype = classic", 0},
		{"quorum", "[queuesettings]\ntype = quorum", 4},
		{"quorum explicit", "[rabbitmq]\nonfailure = 6\n[queuesettings]\ntype = quorum", 6},
	} {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, parse(t, test.data).OnFailure())
		})
	}
}
