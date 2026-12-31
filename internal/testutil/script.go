// Package testutil holds helpers shared by tests.
package testutil

import (
	"os"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

// WriteScript writes an executable script that is safe to exec immediately.
func WriteScript(t *testing.T, path, script string) {
	t.Helper()
	// A child forked mid-write inherits the fd, so exec fails with ETXTBSY (golang/go#22315).
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	require.NoError(t, os.WriteFile(path, []byte(script), 0o700)) //nolint:gosec
}
