package command_test

import (
	"io"
	"strings"
	"testing"

	"github.com/oalders/is/command"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCappedBufferLimitsOutput(t *testing.T) {
	t.Parallel()

	const limit = 10
	buffer := command.NewCappedBuffer(limit)
	n, err := buffer.Write([]byte("sssss"))
	require.NoError(t, err)
	assert.Equal(t, 5, n)
	// Hiding strings.Reader's WriteTo makes io.Copy use dst.ReadFrom if it has one.
	src := struct{ io.Reader }{strings.NewReader(strings.Repeat("s", 2*limit))}
	copied, err := io.Copy(buffer, src)
	require.NoError(t, err)
	assert.Equal(t, int64(2*limit), copied, "writes past the cap are discarded, not rejected")
	assert.Equal(t, strings.Repeat("s", limit), buffer.String())
	assert.True(t, buffer.Truncated())
}

func TestCappedBufferAcceptsOutputAtTheLimit(t *testing.T) {
	t.Parallel()

	const limit = 10
	buffer := command.NewCappedBuffer(limit)
	_, err := buffer.Write([]byte(strings.Repeat("s", limit)))
	require.NoError(t, err)
	assert.False(t, buffer.Truncated())

	_, err = buffer.Write([]byte("s"))
	require.NoError(t, err)
	assert.True(t, buffer.Truncated())
}
