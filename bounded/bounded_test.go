package bounded_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/oalders/is/bounded"
	"github.com/stretchr/testify/assert"
)

func TestCallReturnsOnDeadline(t *testing.T) {
	t.Parallel()
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	got, err := bounded.Call(ctx, func() (int, error) {
		<-block
		return 1, nil
	})
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Zero(t, got)
}

func TestCallReturnsResult(t *testing.T) {
	t.Parallel()
	want := errors.New("boom")
	got, err := bounded.Call(context.Background(), func() (int, error) {
		return 42, want
	})
	assert.Equal(t, 42, got)
	assert.ErrorIs(t, err, want)
}
