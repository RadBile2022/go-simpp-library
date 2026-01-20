package notification

import (
	"context"
)

type NotificationChannel interface {
	Send(ctx context.Context, e *Notification) error
}

type NotificationChannelCode string

const (
	NotifChannelEmail    NotificationChannelCode = "email"
	NotifChannelWhatsapp NotificationChannelCode = "whatsapp"
	NotifChannelInApp    NotificationChannelCode = "in_app"
)

type Notification struct {
	*NotificationRecipient

	NotificationType    NotificationType        `json:"notification_type" gorm:"not null;type:varchar(15);"`
	NotificationChannel NotificationChannelCode `json:"notification_channel" gorm:"not null;type:varchar(50);"`
	NotificationPayload any                     `json:"notification_payload" gorm:"type:jsonb;serializer:json;"`
}

type NotificationRecipient struct {
	RecipientID      uint    `json:"recipient_id" gorm:"not null;varchar(50);"`
	RecipientName    string  `json:"recipient_name" gorm:"not null;varchar(100);"`
	RecipientAddress *string `json:"recipient_address" gorm:"varchar(100);"` // target user's identity, e.g: email address, or phone number
}

func (n *Notification) Copy(ch NotificationChannelCode, ra *string) *Notification {
	newN := &Notification{
		NotificationRecipient: &NotificationRecipient{
			RecipientID:   n.RecipientID,
			RecipientName: n.RecipientName,
		},
	}
	newN.RecipientAddress = ra
	newN.NotificationType = n.NotificationType
	newN.NotificationChannel = ch
	newN.NotificationPayload = n.NotificationPayload
	return newN
}
