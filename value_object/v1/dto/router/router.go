package router

import (
	"log/slog"
	"net/http"

	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/dto/response"
)

type RootHandler func(http.ResponseWriter, *http.Request) error

func (h RootHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	err := h(w, r)
	if err == nil {
		return
	}

	response.Error(r.Context(), err, w)
}

func (h RootHandler) ToHandlerFunc() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)
		if err != nil {
			response.Error(r.Context(), err, w)
		}
	}
}

func Handle(fn any) http.HandlerFunc {
	if h, ok := fn.(func(http.ResponseWriter, *http.Request) error); ok {
		return RootHandler(h).ToHandlerFunc()
	}

	slog.Error("invalid handler type", slog.String("expected", "func(http.ResponseWriter, *http.Request) error"))

	return func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
