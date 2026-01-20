package ratelimiter

import (
	"net/http"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/dto/response"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
	"github.com/go-chi/httprate"
)

func Middleware(rate int, period time.Duration) func(http.Handler) http.Handler {
	limitHandler := func(w http.ResponseWriter, r *http.Request) {
		response.Error(
			r.Context(),
			handling.NewHttpError(nil, http.StatusTooManyRequests, "too many requests", handling.ERR_TOO_MANY_REQUESTS),
			w,
		)
	}

	keyFuncs := []httprate.KeyFunc{
		httprate.KeyByIP,
		httprate.KeyByEndpoint,
		httprate.KeyByRealIP,
	}

	return httprate.Limit(
		rate,
		period,
		httprate.WithKeyFuncs(keyFuncs...),
		httprate.WithLimitHandler(limitHandler),
	)
}
