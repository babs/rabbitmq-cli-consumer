package processor

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrors_Unwrap(t *testing.T) {
	cause := errors.New("cause")
	assert.ErrorIs(t, NewCreateCommandError(cause), cause)
	assert.ErrorIs(t, NewAcknowledgmentError(cause), cause)
}
