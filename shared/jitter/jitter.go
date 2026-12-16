package jitter

import (
	"context"
	"math/rand/v2"
	"time"
)

func Delay(ctx context.Context, enabled bool, min, max time.Duration) error {
	if !enabled {
		return nil
	}
	if min < 0 {
		min = 0
	}
	if max < min {
		max = min
	}

	delay := min
	if max > min {
		delay += time.Duration(rand.Int64N(int64(max-min) + 1))
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
