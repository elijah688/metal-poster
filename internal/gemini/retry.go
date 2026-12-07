package gemini

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

// Retry is how often and how long to wait when Gemini is busy. The wait
// starts at First, doubles after each try, and never passes Max.
type Retry struct {
	Attempts int // total tries, the first one included
	First    time.Duration
	Max      time.Duration
}

// DefaultRetry tries 5 times over about half a minute.
var DefaultRetry = Retry{Attempts: 5, First: 2 * time.Second, Max: 16 * time.Second}

// Do calls fn, and calls it again with backoff while it returns ErrBusy.
// Any other error stops at once. Use it for every Gemini call: Words and
// both images.
func Do[T any](ctx context.Context, r Retry, fn func(context.Context) (T, error)) (T, error) {
	attempts := max(r.Attempts, 1)
	wait := r.First
	for try := 1; ; try++ {
		v, err := fn(ctx)
		if err == nil || !errors.Is(err, ErrBusy) {
			return v, err
		}
		if try == attempts {
			return v, fmt.Errorf("gave up after %d tries: %w", attempts, err)
		}
		// Jitter: wait between 0.5 and 1.5 times the current step.
		d := wait
		if d > 0 {
			d = time.Duration(rand.Int64N(int64(d))) + d/2
		}
		select {
		case <-ctx.Done():
			var zero T
			return zero, ctx.Err()
		case <-time.After(d):
		}
		wait = min(wait*2, r.Max)
	}
}
