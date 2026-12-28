package command_test

import (
	"testing"

	"github.com/babs/rabbitmq-cli-consumer/command"
	"github.com/babs/rabbitmq-cli-consumer/delivery"
	"github.com/babs/rabbitmq-cli-consumer/internal/logtest"
	"github.com/stretchr/testify/assert"
)

var commandLineTests = []struct {
	name string
	line string
	args []string
	err  string
}{
	{"plain", "app one two", []string{"app", "one", "two"}, ""},
	{"double quotes", `"/my app/run" --name "John Doe"`, []string{"/my app/run", "--name", "John Doe"}, ""},
	{"single quotes", `app 'a "b" c'`, []string{"app", `a "b" c`}, ""},
	{"quotes within argument", `app --name="John Doe"`, []string{"app", "--name=John Doe"}, ""},
	{"empty argument", `app "" b`, []string{"app", "", "b"}, ""},
	{"repeated spaces", "app  one ", []string{"app", "one"}, ""},
	{"windows path", `"C:\Program Files\app.exe" C:\tmp\x`, []string{`C:\Program Files\app.exe`, `C:\tmp\x`}, ""},
	{"unclosed quote", `app "one`, nil, `missing closing " in executable: app "one`},
	{"empty", "", nil, "no executable given"},
}

func TestCommandLine(t *testing.T) {
	builders := map[string]func() command.Builder{
		"argument": func() command.Builder { return &command.ArgumentBuilder{} },
		"pipe":     func() command.Builder { return &command.PipeBuilder{} },
	}
	for kind, newBuilder := range builders {
		for _, test := range commandLineTests {
			t.Run(kind+" "+test.name, func(t *testing.T) {
				b, err := command.NewBuilder(newBuilder(), test.line, false, logtest.Discard(), nil, nil)
				if test.err != "" {
					assert.EqualError(t, err, test.err)
					return
				}
				if !assert.NoError(t, err) {
					return
				}
				cmd, err := b.GetCommand(delivery.Properties{}, delivery.Info{}, nil)
				assert.NoError(t, err)
				args := cmd.Args
				if kind == "argument" {
					// The last argument is the message.
					args = args[:len(args)-1]
				}
				assert.Equal(t, test.args, args)
				for _, f := range cmd.ExtraFiles {
					_ = f.Close()
				}
			})
		}
	}
}
