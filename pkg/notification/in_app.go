package notification

import (
	"context"
	"encoding/json"

	"github.com/dev-digitalproject/go-simpp-library/infrastructure"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
)

func NewChannelInApp(infra infrastructure.RabbitMq) NotificationChannel {
	return &notificationChannelInApp{
		rmq: infra,
	}
}

type notificationChannelInApp struct {
	rmq infrastructure.RabbitMq
}

// Send implements NotificationChannel.
func (n *notificationChannelInApp) Send(ctx context.Context, e *Notification) error {
	bodyBytes, err := json.Marshal(e)
	if err != nil {
		return handling.NewHttpError500(err)
	}
	if err := n.rmq.Publish("NOTIFICATION_EXCHANGE", "NOTIFICATION_ROUTING", bodyBytes); err != nil {
		return handling.NewHttpError500(err)
	}
	return nil
}
