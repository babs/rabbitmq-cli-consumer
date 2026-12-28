package command_test

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/babs/rabbitmq-cli-consumer/command"
	"github.com/babs/rabbitmq-cli-consumer/delivery"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
)

const emptyPropertiesString = "{\"properties\":{\"application_headers\":null,\"content_type\":\"\",\"content_encoding\":\"\",\"delivery_mode\":0,\"priority\":0,\"correlation_id\":\"\",\"reply_to\":\"\",\"expiration\":\"\",\"message_id\":\"\",\"timestamp\":\"0001-01-01T00:00:00Z\",\"type\":\"\",\"user_id\":\"\",\"app_id\":\"\"},\"delivery_info\":{\"message_count\":0,\"consumer_tag\":\"\",\"delivery_tag\":0,\"redelivered\":false,\"exchange\":\"\",\"routing_key\":\"\"}}"

var pipeBuilderGetCommandtests = []struct {
	name    string
	capture bool
}{
	{
		"default",
		false,
	},
	{
		"complex command",
		false,
	},
	{
		"capture",
		true,
	},
}

func TestPipeBuilder_GetCommand(t *testing.T) {
	for _, test := range pipeBuilderGetCommandtests {
		t.Run(test.name, func(t *testing.T) {
			b, ib, eb := createAndAssertBuilder(t, &command.PipeBuilder{}, test.name, test.capture)
			cmd := createAndAssertCommand(t, b, []byte(test.name))
			assert.Equal(t, strings.Split(test.name, " "), cmd.Args)
			assert.NotNil(t, cmd.Stdin)
			input, _ := io.ReadAll(cmd.Stdin)
			assert.Equal(t, test.name, string(input))
			assert.NotNil(t, cmd.ExtraFiles)
			metadata, _ := io.ReadAll(cmd.ExtraFiles[0])
			assert.Equal(t, emptyPropertiesString, string(metadata))
			assert.Equal(t, os.Environ(), cmd.Env)
			assertWriter(t, ib, cmd.Stdout, test.capture)
			assertWriter(t, eb, cmd.Stderr, test.capture)
		})
	}
}

// TestPipeBuilder_LargeMetadata ensures metadata exceeding the capacity of the pipe does not block.
func TestPipeBuilder_LargeMetadata(t *testing.T) {
	b, _, _ := createAndAssertBuilder(t, &command.PipeBuilder{}, "large", false)
	value := strings.Repeat("x", 1024*1024)
	done := make(chan *os.File, 1)
	go func() {
		cmd, err := b.GetCommand(delivery.Properties{Headers: amqp.Table{"large": value}}, delivery.Info{}, nil)
		if err != nil {
			t.Errorf("failed to create command: %v", err)
			close(done)
			return
		}
		done <- cmd.ExtraFiles[0]
	}()

	select {
	case f := <-done:
		if f == nil {
			return
		}
		defer func() { _ = f.Close() }()
		var metadata struct {
			Properties delivery.Properties `json:"properties"`
		}
		assert.NoError(t, json.NewDecoder(f).Decode(&metadata))
		assert.Equal(t, value, metadata.Properties.Headers["large"])
	case <-time.After(5 * time.Second):
		t.Fatal("creating the command blocks")
	}
}
