package version_test

import (
	"testing"

	"github.com/oalders/is/version"
	"github.com/stretchr/testify/assert"
)

func TestCompareCLIVersions(t *testing.T) {
	t.Parallel()
	_, err := version.NewVersion("3.3")
	assert.NoError(t, err)

	_, err = version.NewVersion("hunter2")
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "hunter2")
}
