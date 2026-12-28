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
	// io.Copy must go through Write, not a ReadFrom that bypasses the cap.
	copied, err := io.Copy(buffer, strings.NewReader(strings.Repeat("s", 2*limit)))
	require.NoError(t, err)
	assert.Equal(t, int64(2*limit), copied, "writes past the cap are discarded, not rejected")
	assert.Equal(t, strings.Repeat("s", limit), buffer.String())
	assert.True(t, buffer.Truncated())
}
