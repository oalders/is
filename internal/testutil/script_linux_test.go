package testutil_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/oalders/is/internal/testutil"
	"github.com/stretchr/testify/require"
)

// Linux only: macOS can take seconds to first exec a new file.
func TestWriteScriptDuringForks(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	var forkers sync.WaitGroup
	defer forkers.Wait()
	defer cancel()
	for range 4 {
		forkers.Go(func() {
			for ctx.Err() == nil {
				_ = exec.CommandContext(ctx, "true").Run()
			}
		})
	}

	path := filepath.Join(t.TempDir(), "script")
	for range 200 {
		testutil.WriteScript(t, path, "#!/bin/sh\n")
		require.NoError(t, exec.CommandContext(ctx, path).Run())
	}
}
