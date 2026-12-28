package main_test

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"testing"

	"github.com/babs/rabbitmq-cli-consumer"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

var exitErrHandlerTests = []struct {
	name string
	err  error
	out  string
	exit string
}{
	{
		"empty",
		nil,
		"",
		"",
	},
	{
		"exitCode",
		cli.Exit("", 42),
		"",
		"os.Exit called with: 42",
	},
	{
		"output",
		fmt.Errorf("normal error"),
		"normal error\n",
		"os.Exit called with: 1",
	},
	{
		"exitCodeOutput",
		cli.Exit("exit code error", 42),
		"exit code error\n",
		"os.Exit called with: 42",
	},
	{
		"outputFormatted",
		fmt.Errorf("nested: %w", fmt.Errorf("error")),
		"nested: error\n",
		"os.Exit called with: 1",
	},
}

func TestExitErrHandler(t *testing.T) {
	log.SetFlags(0)
	restore := main.SetExit(func(code int) {
		panic(fmt.Sprintf("os.Exit called with: %v", code))
	})
	defer restore()
	for _, test := range exitErrHandlerTests {
		t.Run(test.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			log.SetOutput(buf)
			h := func() {
				main.ExitErrHandler(context.Background(), nil, test.err)
			}
			if test.exit == "" {
				h()
			} else {
				assert.PanicsWithValue(t, test.exit, h, "os.Exit was not called")
			}
			assert.Equal(t, test.out, buf.String())
		})
	}

}
