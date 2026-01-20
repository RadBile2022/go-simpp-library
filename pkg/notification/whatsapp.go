package notification

import (
	"context"
	"encoding/json"

	"github.com/dev-digitalproject/go-simpp-library/infrastructure"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
)

func NewChannelWhatsapp(infra infrastructure.RabbitMq) NotificationChannel {
	return &notificationChannelWhatsapp{
		rmq: infra,
	}
}

type notificationChannelWhatsapp struct {
	rmq infrastructure.RabbitMq
}

// Send implements NotificationChannel.
func (n *notificationChannelWhatsapp) Send(ctx context.Context, e *Notification) error {
	bodyBytes, err := json.Marshal(e)
	if err != nil {
		return handling.NewHttpError500(err)
	}

	if err := n.rmq.Publish("WHATSAPP_EXCHANGE", "WHATSAPP_ROUTING", bodyBytes); err != nil {
		return handling.NewHttpError500(err)
	}

	return nil
}
