package main_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

var loadConfigurationTest = []struct {
	name  string
	args  []string
	err   error
	url   string
	queue string
}{
	{
		"default",
		[]string{"--configuration", "fixtures/default.conf"},
		nil,
		"",
		"test",
	},
	{
		"missingFlags",
		[]string{},
		cli.Exit("", 1),
		"",
		"",
	},
	{
		"missingFile",
		[]string{"--configuration", "/does/not/exits.conf"},
		fmt.Errorf("failed parsing configuration: %w", openError("/does/not/exits.conf")),
		"",
		"",
	},
	{
		"url",
		[]string{"--configuration", "fixtures/default.conf", "--url", "amqp://amqp.example.com:1234"},
		nil,
		"amqp://amqp.example.com:1234",
		"test",
	},
	{
		"queue",
		[]string{"--configuration", "fixtures/default.conf", "--queue-name", "someOtherQueue"},
		nil,
		"",
		"someOtherQueue",
	},
}

// openError returns the platform specific error for opening a missing file.
func openError(name string) error {
	_, err := os.Open(name)

	return err
}

func TestLoadConfiguration(t *testing.T) {
	for _, test := range loadConfigurationTest {
		t.Run(test.name, func(t *testing.T) {
			cfg, err := load(t, test.args...)
			assert.Equal(t, err, test.err)
			if test.err == nil {
				assert.NotNil(t, cfg)
				assert.Equal(t, cfg.RabbitMq.AmqpUrl, test.url)
				assert.Equal(t, cfg.RabbitMq.Queue, test.queue)
			}
		})
	}
}
