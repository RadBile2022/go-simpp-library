package webhook

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"github.com/dev-digitalproject/go-simpp-library/infrastructure"
	"github.com/go-chi/chi/v5"
	"github.com/spf13/viper"
)

type WebhookGatewayType string

const (
	TypeHTTP WebhookGatewayType = "http"
	TypeAMQP WebhookGatewayType = "amqp"
)

type WebhookData struct {
	Path    string `json:"path"`
	Payload string `json:"payload"`

	RequestId        string `json:"request_id"`
	RequestUserAgent string `json:"request_user_agent"`
	RequestIp        string `json:"request_ip"`

	ServiceName string `json:"service_name"`
	ServiceCode string `json:"service_code"`
}

type WebhookHandler func(ctx context.Context, data *WebhookData) error

type WebhookGateway interface {
	RegisterPath(path string, handler WebhookHandler) WebhookGateway

	Start() error
	Close() error
}

type WebhookOptions struct {
	Type       WebhookGatewayType
	HttpRouter chi.Router
	AMQPUrl    string
}

func New(opts *WebhookOptions) WebhookGateway {
	var gateway WebhookGateway

	switch opts.Type {
	case TypeHTTP:
		viper.SetDefault("WEBHOOK_HTTP_METHOD", "GET")
		if opts.HttpRouter == nil {
			slog.Error("Webhhok.New HttpRouter is required")
			os.Exit(1)
		}
		httpMethod := strings.ToUpper(viper.GetString("WEBHOOK_HTTP_METHOD"))
		if httpMethod != "POST" && httpMethod != "GET" {
			slog.Error("Webhhok.New WEBHOOK_HTTP_METHOD must be POST or GET")
			os.Exit(1)
		}
		gateway = NewHttp(&HttpOptions{
			Router: opts.HttpRouter,
			Method: httpMethod,
		})
	case TypeAMQP:
		ampqUrl := viper.GetString("WEBHOOK_AMQP_URL")
		if ampqUrl == "" {
			slog.Error("Webhook.New WEBHOOK_AMQP_URL is required")
			os.Exit(1)
		}
		rmq := infrastructure.NewRabbit(infrastructure.RabbitConfig{
			RabbitConnection: ampqUrl,
		})
		gateway = NewAmpq(rmq)
	}

	return gateway
}
