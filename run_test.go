package snapctl

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCommandResult(t *testing.T) {
	output := []byte("  first line\nsecond line\r\n")
	result, err := commandResult(output, nil)
	require.NoError(t, err)
	require.Equal(t, "first line\nsecond line", result)

	cause := errors.New("exit status 1")
	result, err = commandResult(output, cause)
	require.Empty(t, result)
	require.ErrorIs(t, err, cause)
	require.EqualError(t, err, "exit status 1: first line\nsecond line")

	_, err = commandResult([]byte(" \n"), cause)
	require.Equal(t, cause, err)
}
