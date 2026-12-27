// Package bounded runs blocking calls that cannot take a context so that
// callers still honour a context's deadline and cancellation.
package bounded

import (
	"context"
	"fmt"
)

type result[T any] struct {
	val T
	err error
}

// Call runs fn and returns its result, or ctx's error if ctx is done first.
// fn is not stopped on cancellation; it is abandoned to finish or die with
// the process.
//
//nolint:ireturn // generic passthrough of fn's result type
func Call[T any](ctx context.Context, fn func() (T, error)) (T, error) {
	// Buffered so the goroutine can always send and exit, even after we stop listening.
	done := make(chan result[T], 1)
	go func() {
		val, err := fn()
		done <- result[T]{val, err}
	}()

	select {
	case res := <-done:
		return res.val, res.err
	case <-ctx.Done():
		var zero T
		return zero, fmt.Errorf("call abandoned: %w", ctx.Err())
	}
}
