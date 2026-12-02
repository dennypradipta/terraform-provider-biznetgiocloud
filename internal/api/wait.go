package api

import (
	"context"
	"fmt"
	"time"
)

// State is the result of classifying an object being polled.
type State int

const (
	// Pending means the condition is not final yet; poll again.
	Pending State = iota
	// Ready means the object can be used.
	Ready
	// Failed means further waiting is useless.
	Failed
)

// Wait polls get until classify returns Ready or Failed.
// The deadline follows ctx; every=0 means 5 seconds.
func Wait[T any](
	ctx context.Context,
	every time.Duration,
	get func(context.Context) (T, error),
	classify func(T) (State, string),
) (T, error) {
	var zero T
	if every <= 0 {
		every = 5 * time.Second
	}
	for {
		v, err := get(ctx)
		if err != nil {
			return zero, err
		}
		state, label := classify(v)
		switch state {
		case Ready:
			return v, nil
		case Failed:
			return zero, fmt.Errorf("biznetgio: stopped in state %q", label)
		}
		select {
		case <-ctx.Done():
			return zero, fmt.Errorf("biznetgio: timed out waiting for ready: %w", ctx.Err())
		case <-time.After(every):
		}
	}
}
