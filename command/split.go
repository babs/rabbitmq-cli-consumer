package command

import (
	"errors"
	"fmt"
	"strings"
)

// splitCommand splits a command line into the executable and its arguments.
//
// Arguments are separated by white space. Single or double quotes group text containing white space. A backslash has no
// special meaning, so Windows paths can be used as they are.
func splitCommand(line string) (string, []string, error) {
	var parts []string
	var part strings.Builder
	var quote rune
	inPart := false

	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			part.WriteRune(r)
		case r == '\'' || r == '"':
			quote = r
			inPart = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if inPart {
				parts = append(parts, part.String())
				part.Reset()
				inPart = false
			}
		default:
			part.WriteRune(r)
			inPart = true
		}
	}

	if quote != 0 {
		return "", nil, fmt.Errorf("missing closing %c in executable: %s", quote, line)
	}
	if inPart {
		parts = append(parts, part.String())
	}
	if len(parts) == 0 || parts[0] == "" {
		return "", nil, errors.New("no executable given")
	}

	return parts[0], parts[1:], nil
}
