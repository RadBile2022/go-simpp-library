package retrier

import "time"

type RetrierOption func(r *Retrier)

func MaxRetries(MaxRetries int) RetrierOption {
	return func(r *Retrier) {
		r.maxRetries = MaxRetries
	}
}

func BaseDelay(BaseDelay time.Duration) RetrierOption {
	return func(r *Retrier) {
		r.baseDelay = BaseDelay
	}
}

func MaxDelay(MaxDelay time.Duration) RetrierOption {
	return func(r *Retrier) {
		r.maxDelay = MaxDelay
	}
}
