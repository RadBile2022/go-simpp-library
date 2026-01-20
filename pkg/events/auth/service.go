package auth_event

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"strconv"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

var (
	ErrAuthEventConsumerClosed   = errors.New("auth event consumer is closed")
	ErrAuthEventContextCancelled = errors.New("auth event consumer context cancelled")
	ErrInvalidAuthEventPayload   = errors.New("invalid auth event payload")
)

type AuthEventConsumerHandler interface {
	OnAuthEvent(ctx context.Context, event AuthEventPayload) error
}

type AuthEventConsumerService interface {
	Start(ctx context.Context) error

	AddHandler(handler any)
}

func NewAuthEventConsumerService(
	authEventMq AuthEventConsumerMq,
	config *AuthEventConfig,
) AuthEventConsumerService {
	handlers := make([]AuthEventConsumerHandler, 0)

	return &authEventConsumerService{
		handlers:    handlers,
		authEventMq: authEventMq,
		config:      config,
	}
}

type authEventConsumerService struct {
	handlers []AuthEventConsumerHandler

	authEventMq AuthEventConsumerMq
	config      *AuthEventConfig
}

// AddHandler implements AuthEventConsumerService.
func (c *authEventConsumerService) AddHandler(handler any) {
	if handler == nil {
		return
	}
	if validHandler, ok := handler.(AuthEventConsumerHandler); ok {
		c.handlers = append(c.handlers, validHandler)
	}
}

func (c *authEventConsumerService) Start(ctx context.Context) error {
	err := c.consumeWithRetry(ctx, 0)
	if err != nil {
		return err
	}
	slog.Info("Auth event consumer started successfully")
	return nil
}

func (c *authEventConsumerService) consumeWithRetry(ctx context.Context, retry int) error {
	if retry > 5 {
		return fmt.Errorf("authEventConsumer.consumeWithRetry: exceeded max retries to consume messages")
	}

	published, err := c.authEventMq.Consume()
	if err != nil {
		return fmt.Errorf("failed to consume auth event messages: %w", err)
	}

	go func() {
		err := c.consume(ctx, published)
		if err != nil && errors.Is(err, ErrAuthEventConsumerClosed) && retry < 5 {
			slog.Info("downloadJobConsumer.consumeWithRetry: consumer closed, retrying...",
				slog.Int("retry", retry+1))
			time.Sleep(2 * time.Second)
			_ = c.consumeWithRetry(ctx, retry+1)
			return
		}
	}()
	return nil
}

func (c *authEventConsumerService) consume(ctx context.Context, ds <-chan amqp091.Delivery) error {
	slog.Info("authEventConsumer: start listening for messages")

	for {
		select {
		case <-ctx.Done():
			slog.Info("authEventConsumer.consume: context cancelled, stopping message consumption")
			return ErrAuthEventContextCancelled
		case delivery, ok := <-ds:
			if !ok {
				slog.Info("authEventConsumer.consume: message channel closed, stopping consumption")
				return ErrAuthEventConsumerClosed
			}
			c.handler(ctx, delivery)
		}
	}
}

func (c *authEventConsumerService) handler(ctx context.Context, delivery amqp091.Delivery) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("authEventConsumer.handleMessage: recovered from panic",
				"panic", r,
				"message_id", delivery.MessageId,
			)
			_ = delivery.Reject(false)
		}
	}()

	attempt := c.getAttemptCount(delivery)

	if err := c.handleAuthEvent(delivery.Body, delivery); err != nil {
		c.handleFailedMessage(delivery, err, attempt)
		return
	}

	_ = delivery.Ack(false)
}

func (c *authEventConsumerService) handleFailedMessage(delivery amqp091.Delivery, processingErr error, attempt int) {
	slog.Error("Message processing failed",
		"error", processingErr,
		"attempt", attempt,
		"max_attempts", c.config.MaxRetryCount,
		"message_id", delivery.MessageId)

	if attempt >= c.config.MaxRetryCount {
		slog.Warn("Max attempts reached, message will go to failed queue",
			"attempt", attempt,
			"max_attempts", c.config.MaxRetryCount,
			"message_id", delivery.MessageId)

		_ = delivery.Reject(false)
		return
	}

	slog.Info("Scheduling retry via delayed exchange",
		"attempt", attempt,
		"next_attempt", attempt+1,
		"retry_delay_ms", c.config.RetryDelay,
		"message_id", delivery.MessageId)

	c.scheduleRetry(delivery, processingErr, attempt+1)

	_ = delivery.Ack(false)
}

func (c *authEventConsumerService) scheduleRetry(delivery amqp091.Delivery, processingErr error, nextAttempt int) {
	headers := make(amqp091.Table)
	if delivery.Headers != nil {
		maps.Copy(headers, delivery.Headers)
	}

	headers["x-attempt"] = nextAttempt
	headers["x-retry-at"] = time.Now().Unix()
	headers["x-last-error"] = processingErr.Error()
	headers["x-service-name"] = c.config.ConsumerName
	headers["x-process-id"] = delivery.MessageId

	if hostname, err := os.Hostname(); err == nil {
		headers["x-hostname"] = hostname
	}

	delay := time.Duration(c.config.RetryDelay) * time.Millisecond

	err := c.authEventMq.PublishDelayHeader(delivery.Body, delay, headers)
	if err != nil {
		slog.Error("Failed to schedule retry via delayed exchange",
			"error", err,
			"next_attempt", nextAttempt,
			"message_id", delivery.MessageId)
		return
	}

	slog.Info("Retry scheduled via delayed exchange",
		"next_attempt", nextAttempt,
		"delay_ms", c.config.RetryDelay,
		"routing_key", c.config.QueueName,
		"message_id", delivery.MessageId)
}

func (c *authEventConsumerService) handleAuthEvent(body []byte, delivery amqp091.Delivery) error {
	ctx := context.Background()

	defer func() {
		if r := recover(); r != nil {
			_ = delivery.Reject(false)
		}
	}()

	var event AuthEventPayload
	if err := json.Unmarshal(body, &event); err != nil {
		_ = delivery.Ack(false)
		return ErrInvalidAuthEventPayload
	}

	if event.Data.ID == 0 {
		_ = delivery.Ack(false)
		return nil
	}

	attempt := c.getAttemptCount(delivery)

	doneCh := make(chan struct{})
	errCh := make(chan error, 1)

	go func() {
		if err := c.processAuthEvent(ctx, event, attempt); err != nil {
			errCh <- err
			return
		}
		close(doneCh)
	}()

	select {
	case <-ctx.Done():
		_ = delivery.Reject(false)
		return ErrAuthEventContextCancelled
	case err := <-errCh:
		return err
	case <-doneCh:
		return nil
	}
}

func (c *authEventConsumerService) getAttemptCount(delivery amqp091.Delivery) int {
	if delivery.Headers == nil {
		return 1
	}

	if attemptRaw, exists := delivery.Headers["x-attempt"]; exists {
		if attemptStr, ok := attemptRaw.(string); ok {
			if count, err := strconv.Atoi(attemptStr); err == nil {
				return count
			}
		}
		if count, ok := attemptRaw.(int); ok {
			return count
		}
		if count, ok := attemptRaw.(int32); ok {
			return int(count)
		}
		if count, ok := attemptRaw.(int64); ok {
			return int(count)
		}
	}

	return c.getRetryCount(delivery)
}

func (c *authEventConsumerService) getRetryCount(delivery amqp091.Delivery) int {
	if delivery.Headers == nil {
		return 0
	}

	if retryCountRaw, exists := delivery.Headers["x-retry-count"]; exists {
		if retryCountStr, ok := retryCountRaw.(string); ok {
			if count, err := strconv.Atoi(retryCountStr); err == nil {
				return count + 1
			}
		}
		if count, ok := retryCountRaw.(int); ok {
			return count + 1
		}
		if count, ok := retryCountRaw.(int32); ok {
			return int(count) + 1
		}
		if count, ok := retryCountRaw.(int64); ok {
			return int(count) + 1
		}
	}
	return 1
}

func (c *authEventConsumerService) processAuthEvent(ctx context.Context, event AuthEventPayload, attempt int) error {
	if len(c.handlers) == 0 {
		slog.Warn(
			"No handlers registered for auth event consumer, ignoring event",
			"event", event.Event,
			"user_id", event.Data.ID,
		)
		return nil
	}

	for _, handler := range c.handlers {
		if err := handler.OnAuthEvent(ctx, event); err != nil {
			return err
		}
	}

	return nil
}
