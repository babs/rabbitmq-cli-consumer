package main

import (
	"context"
	"errors"
	"fmt"
	stdlog "log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/babs/rabbitmq-cli-consumer/acknowledger"
	"github.com/babs/rabbitmq-cli-consumer/collector"
	"github.com/babs/rabbitmq-cli-consumer/command"
	"github.com/babs/rabbitmq-cli-consumer/config"
	"github.com/babs/rabbitmq-cli-consumer/consumer"
	"github.com/babs/rabbitmq-cli-consumer/log"
	"github.com/babs/rabbitmq-cli-consumer/processor"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/urfave/cli/v3"
	"log/slog"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// newFlags creates the list of flags known to the application. Flags keep their value, so each instance of the
// application needs its own.
func newFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "url",
			Aliases: []string{"u"},
			Usage:   "Connect with RabbitMQ using `URL`",
			Sources: cli.EnvVars("AMQP_URL"),
		},
		&cli.StringFlag{
			Name:    "executable",
			Aliases: []string{"e"},
			Usage:   "Location of executable",
		},
		&cli.StringFlag{
			Name:    "configuration",
			Aliases: []string{"c"},
			Usage:   "Location of configuration file",
		},
		&cli.BoolFlag{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "Enable logging of output from executable",
		},
		&cli.BoolFlag{
			Name:    "verbose",
			Aliases: []string{"V"},
			Usage:   "Enable verbose mode (logs to stdout and stderr)",
		},
		&cli.BoolFlag{
			Name:    "pipe",
			Aliases: []string{"p"},
			Usage:   "Pipe the message via STDIN instead of passing it as an argument. The message metadata will be passed as JSON via fd3.",
		},
		&cli.BoolFlag{
			Name:    "include",
			Aliases: []string{"i"},
			Usage:   "Include metadata. Passes message as JSON data including headers, properties and message body.",
		},
		&cli.BoolFlag{
			Name:  "strict-exit-code",
			Usage: "Strict exit code processing will rise a fatal error if exit code is different from allowed onces.",
		},
		&cli.StringFlag{
			Name:    "queue-name",
			Aliases: []string{"queue", "q"},
			Usage:   "Optional queue name to which can be passed in, without needing to define it in config, if set will override config queue name",
		},
		&cli.BoolFlag{
			Name:  "no-datetime",
			Usage: "prevents the output of date and time in the logs.",
		},
		&cli.BoolFlag{
			Name:  "no-declare",
			Usage: "prevents the queue from being declared.",
		},
		&cli.BoolFlag{
			Name:    "metrics",
			Aliases: []string{"m"},
			Usage:   "enables metric to be exposed.",
		},
		&cli.StringFlag{
			Name:  "web.listen-address",
			Usage: "Address on which to expose metrics and web interface.",
			Value: ":9566",
		},
		&cli.StringFlag{
			Name:  "web.telemetry-path",
			Usage: "Path under which to expose metrics.",
			Value: "/metrics",
		},
		&cli.StringFlag{
			Name:    "count",
			Aliases: []string{"n"},
			Usage:   "Number of message to before exit",
		},
		&cli.StringFlag{
			Name:  "prefetch",
			Usage: "Set the QoS Prefetch value",
		},
	}
}

var ll *slog.Logger

// osExit is replaced in tests.
var osExit = os.Exit

func main() {
	run(os.Args)
}

// run executes the application. Errors of the action are handled by ExitErrHandler, which ends the process. The errors
// left are usage errors, e.g. unknown flags. Those have already been printed.
func run(args []string) {
	if err := NewApp().Run(context.Background(), args); err != nil {
		osExit(1)
	}
}

// NewApp creates a new application instance with just one single action.
func NewApp() *cli.Command {
	app := &cli.Command{}
	app.Name = "rabbitmq-cli-consumer"
	app.Usage = "Consume RabbitMQ easily to any cli program"
	app.Authors = []any{
		"Richard van den Brand <richard@vandenbrand.org>",
		"Christian Häusler <haeusler.christian@mac.com>",
		"Damien Degois <damien@degois.info>",
	}
	app.Version = fmt.Sprintf("%v, commit %v, built at %v", version, commit, date)
	app.Flags = newFlags()
	app.Action = Action
	// Ignore everything after the first argument which is not a flag, e.g. the arguments of an unquoted executable.
	stopAfter := 1
	app.StopOnNthArg = &stopAfter
	app.ExitErrHandler = ExitErrHandler

	app.UsageText = `rabbitmq-cli-consumer --verbose --url amqp://guest:guest@localhost/%2f --queue myqueue --executable '/path/to/your/app argument --flag'

Executable exit codes to message acknowledgement behavior:
  0   Acknowledgement
  3   Reject
  4   Reject and re-queue
  5   Negative acknowledgement
  6   Negative acknowledgement and re-queue

All credits should go to the initial project https://github.com/corvus-ch/rabbitmq-cli-consumer.`

	return app
}

// Action is the function being run when the application gets executed.
func Action(ctx context.Context, c *cli.Command) error {
	if err := checkPlatform(runtime.GOOS, c.Bool("pipe")); err != nil {
		return err
	}

	cfg, err := LoadConfiguration(c)
	if err != nil {
		return err
	}

	l, infW, errW, err := log.NewFromConfig(cfg)
	if err != nil {
		return err
	}
	ll = l

	b := CreateBuilder(c.Bool("pipe"), cfg.RabbitMq.Compression, c.Bool("include"))
	builder, err := command.NewBuilder(b, c.String("executable"), c.Bool("output"), l, infW, errW)
	if err != nil {
		return fmt.Errorf("failed to create command builder: %w", err)
	}

	ack := acknowledger.NewFromConfig(cfg)
	p := processor.New(builder, ack, l)

	client, err := consumer.NewFromConfig(cfg, p, l)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	errs := make(chan error)

	if c.Bool("metrics") {
		ll.Info(fmt.Sprintf("Registering metrics server at %v", c.String("web.listen-address")))
		go func() {
			errs <- setupAndServeMetrics(c.String("web.listen-address"), c.String("web.telemetry-path"))
		}()
	} else {
		ll.Info("Metrics disabled.")
	}

	go func() {
		errs <- consume(ctx, client, l)
	}()

	return <-errs
}

func setupAndServeMetrics(addr string, path string) error {
	srv := &http.Server{
		Addr: addr,
		// Good practice to set timeouts to avoid Slowloris attacks.
		WriteTimeout: time.Second * 15,
		ReadTimeout:  time.Second * 15,
		IdleTimeout:  time.Second * 60,
	}

	prometheus.MustRegister(collector.ProcessCounter)
	prometheus.MustRegister(collector.ProcessDuration)
	prometheus.MustRegister(collector.MessageDuration)

	http.Handle(path, promhttp.Handler())
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<html>
			 <head><title>rabbitmq-cli-consumer</title></head>
			 <body>
			 <h1>rabbitmq-cli-consumer</h1>
			 <p><a href='` + path + `'>Metrics</a></p>
			 </body>
			 </html>`))
	})

	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("failed to serve metrics: %w", err)
	}

	return nil
}

func consume(ctx context.Context, client *consumer.Consumer, l *slog.Logger) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	done := make(chan error, 1)
	go func() {
		done <- client.Consume(ctx)
	}()

	select {
	case <-ctx.Done():
		l.Info("Cancel consumption of messages.")
		// Restore the default behaviour, so a second signal ends the process immediately.
		stop()
		return checkConsumeError(<-done)

	case err := <-done:
		return checkConsumeError(err)
	}
}

func checkConsumeError(err error) error {
	if amqpErr, ok := errors.AsType[*amqp.Error](err); ok && amqpErr.Code == amqp.ConnectionForced {
		return cli.Exit(fmt.Sprintf("connection closed: %v", amqpErr.Reason), 10)
	}

	if _, ok := errors.AsType[*processor.AcknowledgmentError](err); ok {
		return cli.Exit(err, 11)
	}

	return err
}

// ExitErrHandler is a global error handler registered with the application.
func ExitErrHandler(_ context.Context, _ *cli.Command, err error) {
	if err == nil {
		return
	}

	code := 1

	if err.Error() != "" {
		if ll != nil {
			ll.Error(err.Error())
		} else {
			stdlog.Printf("%+v\n", err)
		}
	}

	if exitErr, ok := errors.AsType[cli.ExitCoder](err); ok {
		code = exitErr.ExitCode()
	}

	osExit(code)
}

// CreateBuilder creates a new empty instance of command.Builder.
// The result must be passed to command.NewBuilder before it is ready to be used.
// If pipe is set to true, compression and metadata are ignored.
func CreateBuilder(pipe, compression, metadata bool) command.Builder {
	if pipe {
		return &command.PipeBuilder{
			WithMetadata: metadata,
		}
	}

	return &command.ArgumentBuilder{
		Compressed:   compression,
		WithMetadata: metadata,
	}
}

// LoadConfiguration checks the configuration flags, loads the config from file and updates the config according the flags.
func LoadConfiguration(c *cli.Command) (*config.Config, error) {
	file := c.String("configuration")
	url := c.String("url")
	queue := c.String("queue-name")

	if file == "" && url == "" && queue == "" && c.String("executable") == "" {
		_ = cli.ShowRootCommandHelp(c)
		return nil, cli.Exit("", 1)
	}

	cfg, err := configuration(file)
	if err != nil {
		return nil, fmt.Errorf("failed parsing configuration: %w", err)
	}

	if len(url) > 0 {
		cfg.RabbitMq.AmqpUrl = url
	}

	if queue != "" {
		cfg.RabbitMq.Queue = queue
	}

	if c.IsSet("no-datetime") {
		cfg.Logs.NoDateTime = c.Bool("no-datetime")
	}

	if c.IsSet("verbose") {
		cfg.Logs.Verbose = c.Bool("verbose")
	}

	if c.IsSet("strict-exit-code") {
		cfg.RabbitMq.Stricfailure = c.Bool("strict-exit-code")
	}

	if c.IsSet("no-declare") {
		cfg.QueueSettings.Nodeclare = c.Bool("no-declare")
	}

	if c.IsSet("count") {
		count, err := intFlag(c, "count")
		if err != nil {
			return nil, err
		}
		cfg.MessageLimit.Enabled = true
		cfg.MessageLimit.Count = count
	}

	if c.IsSet("prefetch") {
		prefetch, err := intFlag(c, "prefetch")
		if err != nil {
			return nil, err
		}
		// There is no point in fetching more messages than will be processed.
		if cfg.MessageLimit.Enabled && cfg.MessageLimit.Count > 0 {
			prefetch = min(prefetch, cfg.MessageLimit.Count)
		}
		cfg.Prefetch.Count = prefetch
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// intFlag returns the value of a flag as integer or an error if it is not a number.
func intFlag(c *cli.Command, name string) (int, error) {
	v, err := strconv.Atoi(c.String(name))
	if err != nil {
		return 0, fmt.Errorf("invalid value %q for --%s: must be a number", c.String(name), name)
	}

	return v, nil
}

// checkPlatform ensures the requested options are supported by the operating system.
func checkPlatform(goos string, pipe bool) error {
	if pipe && goos == "windows" {
		return errors.New("--pipe is not supported on Windows: file descriptor 3 can not be passed to the executable")
	}

	return nil
}

func configuration(file string) (*config.Config, error) {
	if file == "" {
		return config.CreateFromString("")
	}

	return config.LoadAndParse(file)
}
