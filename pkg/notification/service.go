package notification

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type NotificationService interface {
	Shutdown()

	Send(ctx context.Context, e *Notification) error
	SendEach(ctx context.Context, es ...*Notification) error
}

func NewService(r NotificationRegistrar, bufferSize int) NotificationService {
	ns := &notificationService{
		registrar:    r,
		notifChan:    make(chan Notification, bufferSize),
		shutdownChan: make(chan struct{}),
	}
	ns.wg.Add(1)
	go ns.processNotifications()
	return ns
}

type notificationService struct {
	registrar    NotificationRegistrar
	notifChan    chan Notification
	shutdownChan chan struct{}
	wg           sync.WaitGroup
}

// SendEach implements NotificationService.
func (n *notificationService) SendEach(ctx context.Context, es ...*Notification) error {
	for _, e := range es {
		if e == nil {
			continue
		}
		_ = n.Send(ctx, e)
	}
	return nil
}

// Send implements NotificationService.
func (n *notificationService) Send(ctx context.Context, e *Notification) error {
	if e == nil {
		return nil
	}

	// skip if has the target channel is not registered
	if !n.registrar.HasChannel(e.NotificationChannel) {
		slog.Error("NotificationService: channel not registered", slog.String("channel", string(e.NotificationChannel)))
		return nil
	}

	select {
	case n.notifChan <- *e:
		slog.Info("NotificationService: notification added to queue", slog.String("channel", string(e.NotificationChannel)))
	default:
		slog.Warn("NotificationService: notification queue is full, dropping notification")
	}
	return nil
}

// Shutdown implements NotificationService.
func (n *notificationService) Shutdown() {
	close(n.shutdownChan)
	n.wg.Wait()
}

func (n *notificationService) processNotifications() {
	defer n.wg.Done()

	const batchSize = 100
	const maxWait = 1 * time.Second

	var batch []Notification
	ticker := time.NewTicker(maxWait)
	defer ticker.Stop()

	slog.Debug("NotificationService: starting notification processing loop")

	for {
		select {
		case entry := <-n.notifChan:
			batch = append(batch, entry)
			if len(batch) >= batchSize {
				n.processBatch(batch)
				batch = batch[:0]
			}

		case <-ticker.C:
			if len(batch) > 0 {
				n.processBatch(batch)
				batch = batch[:0]
			}

		case <-n.shutdownChan:
			if len(batch) > 0 {
				n.processBatch(batch)
			}
			return
		}
	}
}

func (n *notificationService) processBatch(entries []Notification) {
	if len(entries) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	for _, e := range entries {
		c := n.registrar.GetChannel(e.NotificationChannel)
		if c == nil {
			slog.Error("NotificationService: channel not found", slog.String("channel", string(e.NotificationChannel)))
			continue
		}
		if err := c.Send(ctx, &e); err != nil {
			slog.Error("NotificationService: failed to send notification", slog.Any("error", err))
		}
	}
}
