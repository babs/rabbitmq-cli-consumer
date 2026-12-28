package processor

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/babs/rabbitmq-cli-consumer/acknowledger"
	"github.com/babs/rabbitmq-cli-consumer/collector"
	"github.com/babs/rabbitmq-cli-consumer/command"
	"github.com/babs/rabbitmq-cli-consumer/delivery"
	"github.com/prometheus/client_golang/prometheus"
	"log/slog"
)

// Processor describes the interface used by the consumer to process messages.
type Processor interface {
	Process(delivery.Delivery) error
}

// New creates a new processor instance.
func New(b command.Builder, a acknowledger.Acknowledger, l *slog.Logger) Processor {
	return &processor{builder: b, ack: a, log: l}
}

type processor struct {
	Processor
	builder command.Builder
	ack     acknowledger.Acknowledger
	log     *slog.Logger
	mu      sync.Mutex
	cmd     *exec.Cmd
}

// Process creates a new exec command using the builder and executes the command. The message gets acknowledged
// according to the commands exit code using the acknowledger.
func (p *processor) Process(d delivery.Delivery) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	var err error

	p.cmd, err = p.builder.GetCommand(d.Properties(), d.Info(), d.Body())
	defer func() {
		p.cmd = nil
	}()
	if err != nil {
		if nackErr := d.Nack(true); nackErr != nil {
			return NewAcknowledgmentError(nackErr)
		}
		return NewCreateCommandError(err)
	}
	defer closeExtraFiles(p.cmd)

	start := time.Now()
	exitCode := p.run()

	collector.ProcessCounter.With(prometheus.Labels{"exit_code": strconv.Itoa(exitCode)}).Inc()
	collector.ProcessDuration.Observe(time.Since(start).Seconds())
	if !d.Properties().Timestamp.IsZero() {
		collector.MessageDuration.Observe(time.Since(d.Properties().Timestamp).Seconds())
	}

	if err := p.ack.Ack(d, exitCode); err != nil {
		return NewAcknowledgmentError(err)
	}

	return nil
}

func (p *processor) run() int {
	p.log.Info("Processing message...")
	defer p.log.Info("Processed!")

	isolate(p.cmd)

	var out []byte
	var err error
	capture := p.cmd.Stdout == nil && p.cmd.Stderr == nil

	if capture {
		out, err = p.cmd.CombinedOutput()
	} else {
		err = p.cmd.Run()
	}

	if err != nil {
		p.log.Info("Failed. Check error log for details.")
		p.log.Error(fmt.Sprintf("Error: %s\n", err))
		if capture {
			p.log.Error(fmt.Sprintf("Failed: %s", string(out)))
		}

		return exitCode(err)
	}

	return 0
}

func exitCode(err error) int {
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode()
	}

	return 1
}

// closeExtraFiles releases the files handed over to the command. Without this, each message would leak a file descriptor
// and the metadata writer would be stuck if the command did not read its input.
func closeExtraFiles(cmd *exec.Cmd) {
	for _, f := range cmd.ExtraFiles {
		_ = f.Close()
	}
}
