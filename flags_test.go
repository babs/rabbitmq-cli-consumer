package main_test

import (
	"context"
	"io"
	"testing"

	"github.com/babs/rabbitmq-cli-consumer"
	"github.com/babs/rabbitmq-cli-consumer/config"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

// load parses the arguments the way the application does and returns the resulting configuration.
func load(t *testing.T, args ...string) (*config.Config, error) {
	t.Helper()
	var cfg *config.Config
	var err error
	app := main.NewApp()
	app.Writer = io.Discard
	app.ExitErrHandler = func(context.Context, *cli.Command, error) {}
	app.Action = func(_ context.Context, c *cli.Command) error {
		cfg, err = main.LoadConfiguration(c)
		return nil
	}
	if runErr := app.Run(context.Background(), append([]string{"rabbitmq-cli-consumer"}, args...)); runErr != nil {
		t.Fatalf("failed to parse arguments: %v", runErr)
	}

	return cfg, err
}

func TestPrefetch(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		want int
	}{
		{"default", nil, 3},
		{"prefetch", []string{"--prefetch", "10"}, 10},
		{"below count", []string{"--count", "10", "--prefetch", "1"}, 1},
		{"capped by count", []string{"--count", "2", "--prefetch", "10"}, 2},
		{"unlimited count", []string{"--count", "-1", "--prefetch", "10"}, 10},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg, err := load(t, append([]string{"-e", "app"}, test.args...)...)
			assert.NoError(t, err)
			assert.Equal(t, test.want, cfg.PrefetchCount())
		})
	}
}

func TestInvalidNumbers(t *testing.T) {
	for _, name := range []string{"count", "prefetch"} {
		_, err := load(t, "-e", "app", "--"+name, "abc")
		assert.EqualError(t, err, `invalid value "abc" for --`+name+`: must be a number`)
	}
}

// TestQueueFlag ensures the flag used throughout the documentation exists.
func TestQueueFlag(t *testing.T) {
	for _, name := range []string{"--queue", "--queue-name", "-q"} {
		cfg, err := load(t, "-e", "app", name, "myqueue")
		assert.NoError(t, err)
		assert.Equal(t, "myqueue", cfg.QueueName())
	}
}

func TestUnknownFlagExitCode(t *testing.T) {
	code := 0
	defer main.SetExit(func(c int) { code = c })()
	main.Run([]string{"rabbitmq-cli-consumer", "--does-not-exist"})
	assert.Equal(t, 1, code)
}

func TestCheckPlatform(t *testing.T) {
	assert.Error(t, main.CheckPlatform("windows", true))
	assert.NoError(t, main.CheckPlatform("windows", false))
	assert.NoError(t, main.CheckPlatform("linux", true))
}

func TestInvalidQueueType(t *testing.T) {
	_, err := load(t, "-c", "fixtures/invalid_queue_type.conf")
	assert.EqualError(t, err, `invalid configuration: unknown queue type "foo": must be "classic" or "quorum"`)
}

// TestFlagSyntax ensures the supported ways to write flags are preserved.
func TestFlagSyntax(t *testing.T) {
	t.Setenv("AMQP_URL", "amqp://env")

	cfg, err := load(t, "-e", "app", "-no-datetime", "--verbose=true", "-V", "--no-declare", "-n=2", "-q", "test")
	assert.NoError(t, err)
	assert.Equal(t, "amqp://env", cfg.AmqpUrl())
	assert.Equal(t, "test", cfg.QueueName())
	assert.Equal(t, 2, cfg.MessageLimitCount())
	assert.True(t, cfg.IsVerbose())
	assert.False(t, cfg.WithDateTime())
	assert.False(t, cfg.MustDeclareQueue())

	cfg, err = load(t, "-u", "amqp://flag", "-q", "test", "-e", "php", "script.php", "--env=prod", "-q", "other")
	assert.NoError(t, err)
	assert.Equal(t, "amqp://flag", cfg.AmqpUrl())
	assert.Equal(t, "test", cfg.QueueName())
}
