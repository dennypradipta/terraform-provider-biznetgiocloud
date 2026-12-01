package api

import (
	"context"
	"fmt"
	"time"
)

// State hasil klasifikasi objek yang sedang di-poll.
type State int

const (
	// Pending berarti kondisi belum final, poll lagi.
	Pending State = iota
	// Ready berarti objek sudah bisa dipakai.
	Ready
	// Failed berarti menunggu lagi tidak ada gunanya.
	Failed
)

// Wait mem-poll get sampai classify mengembalikan Ready atau Failed.
// Batas waktunya mengikuti ctx; every=0 berarti 5 detik.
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
			return zero, fmt.Errorf("biznetgio: berhenti di state %q", label)
		}
		select {
		case <-ctx.Done():
			return zero, fmt.Errorf("biznetgio: timeout menunggu siap: %w", ctx.Err())
		case <-time.After(every):
		}
	}
}
