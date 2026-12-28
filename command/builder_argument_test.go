package command_test

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/babs/rabbitmq-cli-consumer/command"
	"github.com/stretchr/testify/assert"
)

var argumentBuilderGetCommandTests = []struct {
	name         string
	compressed   bool
	withMetadata bool
	capture      bool
	arg          string
}{
	{
		"default",
		false,
		false,
		false,
		"ZGVmYXVsdA==",
	},
	{
		"metadata",
		false,
		true,
		false,
		"eyJwcm9wZXJ0aWVzIjp7ImFwcGxpY2F0aW9uX2hlYWRlcnMiOm51bGwsImNvbnRlbnRfdHlwZSI6IiIsImNvbnRlbnRfZW5jb2RpbmciOiIiLCJkZWxpdmVyeV9tb2RlIjowLCJwcmlvcml0eSI6MCwiY29ycmVsYXRpb25faWQiOiIiLCJyZXBseV90byI6IiIsImV4cGlyYXRpb24iOiIiLCJtZXNzYWdlX2lkIjoiIiwidGltZXN0YW1wIjoiMDAwMS0wMS0wMVQwMDowMDowMFoiLCJ0eXBlIjoiIiwidXNlcl9pZCI6IiIsImFwcF9pZCI6IiJ9LCJkZWxpdmVyeV9pbmZvIjp7Im1lc3NhZ2VfY291bnQiOjAsImNvbnN1bWVyX3RhZyI6IiIsImRlbGl2ZXJ5X3RhZyI6MCwicmVkZWxpdmVyZWQiOmZhbHNlLCJleGNoYW5nZSI6IiIsInJvdXRpbmdfa2V5IjoiIn0sImJvZHkiOiJtZXRhZGF0YSJ9",
	},
	{
		"compressed",
		true,
		false,
		false,
		"eNpKzs8tKEotLk5NAQQAAP//Fz8ENg==",
	},
	{
		"compressedMetadata",
		true,
		true,
		false,
		"eNpcj81OxDAMhN/F50UK17wDN05cqpDMdi3S2HJcRLXad0f9oSAkH+zRWPPNndREYc7oFO+UVCvn5CxtuCEVWKfY5lovlKU5mg++KCgS/SpoWQq3cVcLKn/ClmGSAorhQmosxr5sRxYz1D2By/5i0LoMLvuFL2XbDPs9ofc04nQ7T+ieJqVIIYTnp21eQ4jbvK2Wk3HusPMzqR774w8nt6us3X9ysszND9bW5wk2ePpfblPCin5IKBSvqXasBfIttfEgMJmd2zh8YDmS36Wsa5ZJDb2jvMBTSZ7o8R0AAP//J0eFAw==",
	},
	{
		"complex command",
		false,
		false,
		false,
		"Y29tcGxleCBjb21tYW5k",
	},
	{
		"outputCapturing",
		false,
		false,
		true,
		"b3V0cHV0Q2FwdHVyaW5n",
	},
}

func TestArgumentBuilder_GetCommand(t *testing.T) {
	for _, test := range argumentBuilderGetCommandTests {
		t.Run(test.name, func(t *testing.T) {
			b, ib, eb := createAndAssertBuilder(t, &command.ArgumentBuilder{
				Compressed:   test.compressed,
				WithMetadata: test.withMetadata,
			}, test.name, test.capture)
			cmd := createAndAssertCommand(t, b, []byte(test.name))
			args := cmd.Args
			if test.compressed {
				// The compressed bytes differ between Go versions, only the content is stable.
				last := len(args) - 1
				args[last], test.arg = inflate(t, args[last]), inflate(t, test.arg)
			}
			assert.Equal(t, append(strings.Split(test.name, " "), test.arg), args)
			assert.Nil(t, cmd.Stdin)
			assert.Nil(t, cmd.ExtraFiles)
			assert.Equal(t, os.Environ(), cmd.Env)
			assertWriter(t, ib, cmd.Stdout, test.capture)
			assertWriter(t, eb, cmd.Stderr, test.capture)
		})
	}
}

func inflate(t *testing.T, arg string) string {
	t.Helper()
	r, err := zlib.NewReader(base64.NewDecoder(base64.StdEncoding, bytes.NewBufferString(arg)))
	if err != nil {
		t.Fatalf("failed to create zlib reader: %v", err)
	}
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("failed to inflate argument: %v", err)
	}

	return string(b)
}
