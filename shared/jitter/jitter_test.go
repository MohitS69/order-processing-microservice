package jitter

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDelay(t *testing.T) {
	t.Run("returns immediately when disabled", func(t *testing.T) {
		start := time.Now()
		if err := Delay(context.Background(), false, time.Second, time.Second); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if time.Since(start) > 50*time.Millisecond {
			t.Fatal("expected disabled delay to return immediately")
		}
	})

	t.Run("waits within configured bounds", func(t *testing.T) {
		start := time.Now()
		if err := Delay(context.Background(), true, 10*time.Millisecond, 20*time.Millisecond); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		elapsed := time.Since(start)
		if elapsed < 10*time.Millisecond {
			t.Errorf("elapsed %v is below min 10ms", elapsed)
		}
		if elapsed > 200*time.Millisecond {
			t.Errorf("elapsed %v is unexpectedly large", elapsed)
		}
	})

	t.Run("respects context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
		defer cancel()

		err := Delay(ctx, true, 200*time.Millisecond, 200*time.Millisecond)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got error: %v, want: %v", err, context.DeadlineExceeded)
		}
	})

	t.Run("handles max smaller than min", func(t *testing.T) {
		if err := Delay(context.Background(), true, 5*time.Millisecond, time.Millisecond); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
