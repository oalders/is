//go:build unix

package command_test

import (
	"context"
	"os/exec"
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
	got, err := output(context.Background(), "stdout", "sleep 4 & echo hello")

	require.ErrorIs(t, err, exec.ErrWaitDelay)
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
	start := time.Now()
	// The trailing ":" stops sh exec'ing sleep, so cancel must reach a grandchild.
	_, err := output(ctx, "stdout", "echo hello; sleep 5; :")

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), 2*time.Second)
}

func TestOutputIgnoresUncapturedStream(t *testing.T) {
	t.Parallel()

	got, err := output(context.Background(), "stdout", "head -c 2097152 /dev/zero >&2; echo hello")

	require.NoError(t, err)
	assert.Equal(t, "hello", got)
}

func TestOutputReturnsOutputOfFailingCommand(t *testing.T) {
	t.Parallel()

	got, err := output(context.Background(), "stderr", "echo oops >&2; exit 3")

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, "oops", got)
}
