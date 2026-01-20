package webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/infrastructure"
	"github.com/rabbitmq/amqp091-go"
)

const (
	webhookQueue       = "webhook_income.queue"
	webhookQueueDlx    = "webhook_income.queue_dlx"
	webhookExchange    = "webhook_income.exchange"
	webhookExchangeDlx = "webhook_income.exchange_dlx"
	webhookRoutingKey  = "webhook_income.routing"
	webhookRoutingDlx  = "webhook_income.routing_dlx"
	webhookConsumer    = "webhook_income.consumer"
)

func NewAmpq(infra infrastructure.RabbitMq) *webhookAmpq {
	w := &webhookAmpq{
		routes: make(map[string]WebhookHandler),
		rmq:    infra,
	}

	err := w.declare()
	if err != nil {
		slog.Error("WebhookAmpq declare error: ", slog.Any("error", err))
		os.Exit(1)
	}

	return w
}

type webhookAmpq struct {
	routes map[string]WebhookHandler
	rmq    infrastructure.RabbitMq
}

// RegisterPath implements WebhookGateway.
func (w *webhookAmpq) RegisterPath(path string, handler WebhookHandler) WebhookGateway {
	var routePath string
	if strings.HasPrefix(path, "/") {
		routePath = path
	} else {
		routePath = "/" + path
	}
	if w.routes[routePath] != nil {
		slog.Error("Webhook path already registered")
		os.Exit(1)
	}
	w.routes[routePath] = handler
	return w
}

// Start implements WebhookGateway.
func (w *webhookAmpq) Start() error {
	ds, err := w.rmq.GetChannel().Consume(webhookQueue, webhookConsumer, false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to consume data: %w", err)
	}
	go w.consume(ds)

	return nil
}

// Close implements WebhookGateway.
func (w *webhookAmpq) Close() error {
	w.rmq.Close()
	return nil
}

func (w *webhookAmpq) declare() error {
	var err error
	ch := w.rmq.GetChannel()
	if err = ch.ExchangeDeclare(webhookExchangeDlx, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(webhookQueueDlx, true, false, false, false, nil); err != nil {
		return err
	}
	if err := ch.QueueBind(webhookQueueDlx, webhookRoutingDlx, webhookExchangeDlx, false, nil); err != nil {
		return err
	}
	if err = ch.ExchangeDeclare(webhookExchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	wqArgs := amqp091.Table{
		"x-dead-letter-exchange":    webhookExchangeDlx,
		"x-dead-letter-routing-key": webhookRoutingDlx,
		"x-message-ttl":             5000, // 5 seconds
	}
	if _, err := ch.QueueDeclare(webhookQueue, true, false, false, false, wqArgs); err != nil {
		return err
	}
	if err := ch.QueueBind(webhookQueue, webhookRoutingKey, webhookExchange, false, nil); err != nil {
		return err
	}
	return nil
}

func (w *webhookAmpq) consume(ds <-chan amqp091.Delivery) {
	slog.Info("WebhookAmpq is start listening")

	consumeFunc := func(handler WebhookHandler, data *WebhookData) error {
		slog.Info("WebhookAmpq.consumer consuming.. ", slog.Any("path", data.Path))

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		return handler(ctx, data)
	}

	for {
		d, ok := <-ds
		if !ok {
			continue
		}

		var data *WebhookData
		err := json.Unmarshal(d.Body, &data)
		if err != nil {
			d.Ack(false)
			slog.Error("failed to decode json", slog.Any("error", err))
			continue
		}

		if data == nil {
			d.Ack(false)
			continue
		}

		handler, ok := w.routes[data.Path]
		if !ok {
			slog.Info("WebhookAmpq.consumer path not found, requeueing.. ", slog.Any("path", data.Path))
			d.Nack(false, true)
			continue
		}

		// 04 is the service code for claim-service
		if data.ServiceCode != "04" {
			slog.Error("WebhookAmpq.consumer invalid service code, requeueing.. ", slog.Any("service_code", data.ServiceCode))
			d.Nack(false, true)
			continue
		}

		err = consumeFunc(handler, data)
		if err != nil {
			slog.Error("WebhookAmpq.consumer failed to consume data", slog.Any("error", err))
			d.Nack(false, false)
		} else {
			d.Ack(false)
		}
	}
}
