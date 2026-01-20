package retrier

import (
	"context"
	"log/slog"
	"math"
	"time"
)

type Retrier struct {
	maxRetries int
	baseDelay  time.Duration
	maxDelay   time.Duration
}

func NewRetrier(opts ...RetrierOption) *Retrier {
	r := &Retrier{
		// default values
		maxRetries: 5,
		baseDelay:  100 * time.Millisecond,
		maxDelay:   5 * time.Second,
	}

	for _, opt := range opts {
		opt(r)
	}

	return r
}

func (r *Retrier) Execute(ctx context.Context, fn func(context.Context, int) error) error {
	var lastErr error

	for attempt := 0; attempt <= r.maxRetries; attempt++ {
		if attempt > 0 {
			delay := r.calculateDelay(attempt)
			slog.Info("Retrying job execution",
				slog.Int("attempt", attempt),
				slog.Duration("delay", delay))

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		err := fn(ctx, attempt)
		if err == nil {
			if attempt > 0 {
				slog.Info("Job completed successfully after retry",
					slog.Int("attempt", attempt))
			}
			return nil
		}

		lastErr = err
		slog.Warn("Job execution failed",
			slog.Int("attempt", attempt),
			slog.Any("error", err))
	}

	return lastErr
}

func (r *Retrier) calculateDelay(attempt int) time.Duration {
	baseDelay := time.Duration(float64(r.baseDelay) * math.Pow(2, float64(attempt-1)))
	return min(baseDelay, r.maxDelay)
}
