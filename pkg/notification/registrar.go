package notification

type NotificationRegistrar interface {
	RegisterChannel(code NotificationChannelCode, channel NotificationChannel) NotificationRegistrar
	GetChannel(code NotificationChannelCode) NotificationChannel
	HasChannel(code NotificationChannelCode) bool

	NewService(bufferSize int) NotificationService
}

func NewRegistrar() NotificationRegistrar {
	return &notificationRegistrar{
		channels: make(map[NotificationChannelCode]NotificationChannel),
	}
}

type notificationRegistrar struct {
	channels map[NotificationChannelCode]NotificationChannel
}

// GetChannel implements NotificationRegistrar.
func (n *notificationRegistrar) GetChannel(code NotificationChannelCode) NotificationChannel {
	if n.HasChannel(code) {
		return n.channels[code]
	}
	return nil
}

// HasChannel implements NotificationRegistrar.
func (n *notificationRegistrar) HasChannel(code NotificationChannelCode) bool {
	_, ok := n.channels[code]
	return ok
}

// NewService implements NotificationRegistrar.
func (n *notificationRegistrar) NewService(bufferSize int) NotificationService {
	return NewService(n, bufferSize)
}

// RegisterChannel implements NotificationRegistrar.
func (n *notificationRegistrar) RegisterChannel(code NotificationChannelCode, channel NotificationChannel) NotificationRegistrar {
	if channel == nil {
		return n
	}
	_, ok := n.channels[code]
	if !ok {
		n.channels[code] = channel
	}
	return n
}
