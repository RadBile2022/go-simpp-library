package webhook

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type HttpOptions struct {
	Router chi.Router
	Method string
}

func NewHttp(opts *HttpOptions) *webhookHttp {
	return &webhookHttp{
		routes: make(map[string]WebhookHandler),
		router: opts.Router,
		method: strings.ToUpper(opts.Method),
	}
}

type webhookHttp struct {
	routes map[string]WebhookHandler
	method string
	router chi.Router
}

// RegisterPath implements WebhookGateway.
func (wh *webhookHttp) RegisterPath(path string, handler WebhookHandler) WebhookGateway {
	var routePath string
	if strings.HasPrefix(path, "/") {
		routePath = path
	} else {
		routePath = "/" + path
	}

	if wh.routes[routePath] != nil {
		slog.Error("Webhook path already registered")
		os.Exit(1)
	}
	wh.routes[routePath] = handler

	return wh
}

func (wh *webhookHttp) registerRoute(routePath string) {
	handlerFunc := func(w http.ResponseWriter, r *http.Request) {
		if rip := realIP(r); rip != "" {
			r.RemoteAddr = rip
		}

		data := &WebhookData{
			Path:    routePath,
			Payload: "",

			RequestId:        uuid.New().String(),
			RequestIp:        r.RemoteAddr,
			RequestUserAgent: r.UserAgent(),
		}

		var payload string
		switch wh.method {
		case "POST":
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			payload = string(body)
		case "GET":
			body := map[string]string{}
			for k, v := range r.URL.Query() {
				if len(v) > 0 {
					body[k] = v[0]
				}
			}
			bodyB, _ := json.Marshal(body)
			payload = string(bodyB)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		data.Payload = payload

		ctx := r.Context()

		err := wh.routes[routePath](ctx, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusAccepted)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}

	wh.router.MethodFunc(wh.method, "/webhook"+routePath, handlerFunc)
}

// Start implements WebhookGateway.
func (wh *webhookHttp) Start() error {
	slog.Debug("WebhookHttp.Start was called")

	for path := range wh.routes {
		wh.registerRoute(path)
	}
	return nil
}

// Close implements WebhookGateway.
func (w *webhookHttp) Close() error {
	return nil
}

var (
	xForwardedFor = http.CanonicalHeaderKey("X-Forwarded-For")
	xRealIP       = http.CanonicalHeaderKey("X-Real-IP")
)

func realIP(r *http.Request) string {
	var ip string

	if xrip := r.Header.Get(xRealIP); xrip != "" {
		ip = xrip
	} else if xff := r.Header.Get(xForwardedFor); xff != "" {
		i := strings.Index(xff, ", ")
		if i == -1 {
			i = len(xff)
		}
		ip = xff[:i]
	}

	return ip
}
