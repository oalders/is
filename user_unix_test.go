//go:build unix

package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/oalders/is/internal/testutil"
	"github.com/oalders/is/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//nolint:paralleltest,nolintlint
func TestSudoerExitStatus(t *testing.T) {
	tests := map[string]struct {
		script  string
		success bool
	}{
		"localized password prompt": {
			script: "#!/bin/sh\necho 'sudo: Ein Passwort ist notwendig' >&2\nexit 1\n",
		},
		"passwordless": {
			script:  "#!/bin/sh\n[ \"$*\" = '-n true' ] || exit 2\necho 'sudo: no password required' >&2\n",
			success: true,
		},
		"sudo not found": {},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if test.script != "" {
				path := filepath.Join(dir, "sudo")
				testutil.WriteScript(t, path, test.script)
			}
			t.Setenv("PATH", dir)
			ctx := types.Context{Context: context.Background()}

			err := (&UserCmd{Sudoer: "sudoer"}).Run(&ctx)

			require.NoError(t, err)
			assert.Equal(t, test.success, ctx.Success)
		})
	}
}
