package httpmiddleware

import (
	"net/http"
	"runtime/debug"

	"github.com/dev-digitalproject/go-simpp-library/pkg/dd"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func Recoverer(next http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rvr := recover(); rvr != nil {
				if rvr == http.ErrAbortHandler {
					// we don't recover http.ErrAbortHandler so the response
					// to the client is aborted, this should not be logged
					panic(rvr)
				}

				if rvr == dd.ErrCauseDD {
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte("dd error occurred, check logs for details"))
				} else {
					logEntry := chimiddleware.GetLogEntry(r)
					if logEntry != nil {
						logEntry.Panic(rvr, debug.Stack())
					} else {
						chimiddleware.PrintPrettyStack(rvr)
					}
				}

				if r.Header.Get("Connection") != "Upgrade" {
					w.WriteHeader(http.StatusInternalServerError)
				}
			}
		}()

		next.ServeHTTP(w, r)
	}

	return http.HandlerFunc(fn)
}
