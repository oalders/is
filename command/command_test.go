//go:build unix

package command_test

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/oalders/is/command"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func output(ctx context.Context, stream, script string) (string, error) {
	return command.Output(ctx, exec.CommandContext(ctx, "sh", "-c", script), stream)
}

// A command that exits after leaving a background process attached to its
// stdout must not block us until that background process exits.
func TestOutputIgnoresOrphanedGrandchild(t *testing.T) {
	t.Parallel()

	start := time.Now()
	got, _ := output(context.Background(), "stdout", "sleep 4 & echo hello")

	assert.Less(t, time.Since(start), 3*time.Second)
	assert.Equal(t, "hello", got)
}

func TestOutputRejectsTooMuchOutputDespiteExitStatus(t *testing.T) {
	t.Parallel()

	_, err := output(context.Background(), "combined", "head -c 2097152 /dev/zero; exit 1")

	require.ErrorIs(t, err, command.ErrOutputTooLarge)
}

func TestOutputReturnsDeadlineExceeded(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := output(ctx, "stdout", "echo hello; sleep 5")

	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestOutputReturnsOutputOfFailingCommand(t *testing.T) {
	t.Parallel()

	got, err := output(context.Background(), "stderr", "echo oops >&2; exit 3")

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, "oops", got)
}

func TestCappedBufferLimitsOutput(t *testing.T) {
	t.Parallel()

	const limit = 10
	buffer := command.NewCappedBuffer(limit)
	chunk := strings.Repeat("s", limit-1)
	for range 3 {
		n, err := buffer.Write([]byte(chunk))
		require.NoError(t, err)
		assert.Equal(t, len(chunk), n, "writes past the cap are discarded, not rejected")
	}
	assert.Equal(t, strings.Repeat("s", limit), buffer.String())
	assert.True(t, buffer.Truncated())
}
