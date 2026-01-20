package notification

import (
	"context"
	"encoding/json"

	"github.com/dev-digitalproject/go-simpp-library/infrastructure"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
)

func NewChannelEmail(infra infrastructure.RabbitMq) NotificationChannel {
	return &notificationChannelEmail{
		rmq: infra,
	}
}

type notificationChannelEmail struct {
	rmq infrastructure.RabbitMq
}

// Send implements NotificationChannel.
func (n *notificationChannelEmail) Send(ctx context.Context, e *Notification) error {
	bodyBytes, err := json.Marshal(e)
	if err != nil {
		return handling.NewHttpError500(err)
	}
	if err := n.rmq.Publish("EMAIL_EXCHANGE", "EMAIL_ROUTING", bodyBytes); err != nil {
		return handling.NewHttpError500(err)
	}
	return nil
}
