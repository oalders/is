// Package command runs external commands and captures their output.
package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	maxOutputBytes = 1024 * 1024
	waitDelay      = time.Second
)

// ErrOutputTooLarge means a command wrote more than Output will capture.
var ErrOutputTooLarge = errors.New("command output too large")

// CappedBuffer keeps the first limit bytes written to it and discards the
// rest, so a noisy command can neither exhaust memory nor block on a full
// pipe. The bytes.Buffer is a named field, not embedded, so that io.Copy
// can't bypass the cap through a promoted ReadFrom.
type CappedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

// NewCappedBuffer returns a CappedBuffer that keeps at most limit bytes.
func NewCappedBuffer(limit int) *CappedBuffer {
	return &CappedBuffer{limit: limit}
}

// Write never fails, so a command doesn't get EPIPE once the cap is reached.
func (b *CappedBuffer) Write(data []byte) (int, error) {
	room := b.limit - b.buf.Len()
	if len(data) > room {
		b.truncated = true
	}
	b.buf.Write(data[:max(0, min(len(data), room))])
	return len(data), nil
}

func (b *CappedBuffer) String() string { return b.buf.String() }

// Truncated reports whether any bytes were discarded.
func (b *CappedBuffer) Truncated() bool { return b.truncated }

// Run runs cmd, whose Stdout and Stderr the caller has set, and cleans up
// its process group if ctx is done.
func Run(ctx context.Context, cmd *exec.Cmd) error {
	// A killed or exited command may leave a child process (e.g. a
	// PyInstaller bootloader's worker) holding our pipes open. WaitDelay stops
	// us from blocking on those pipes until that orphan exits. On cancel, a
	// command that ignores SIGTERM costs us up to WaitDelay beyond the deadline.
	cmd.WaitDelay = waitDelay
	useProcessGroup(cmd)

	err := cmd.Run()
	// Check ctx first: a command SIGTERMed on cancel returns an *exec.ExitError.
	if ctxErr := ctx.Err(); ctxErr != nil {
		// Only on cancel: after a normal exit, leave alone any daemon the
		// command may have started on purpose.
		killProcessGroup(cmd)
		return fmt.Errorf("running %s: %w", cmd.Args[0], ctxErr)
	}
	if err != nil {
		return fmt.Errorf("running %s: %w", cmd.Args[0], err)
	}
	return nil
}

// Output runs cmd and returns the trimmed output of stream (stdout, stderr or
// combined). A ctx error discards the output, and ErrOutputTooLarge wins over
// any exit status. Otherwise the output is returned along with Run's error,
// which may be an *exec.ExitError or exec.ErrWaitDelay.
func Output(ctx context.Context, cmd *exec.Cmd, stream string) (string, error) {
	output := NewCappedBuffer(maxOutputBytes)
	switch stream {
	case "stdout":
		cmd.Stdout = output
	case "stderr":
		cmd.Stderr = output
	case "combined":
		// The same writer for both gives one pipe, keeping lines in order.
		cmd.Stdout = output
		cmd.Stderr = output
	}

	err := Run(ctx, cmd)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return "", err
	}
	if output.Truncated() {
		return "", fmt.Errorf("%w: over %d bytes", ErrOutputTooLarge, maxOutputBytes)
	}
	return strings.TrimSpace(output.String()), err
}
