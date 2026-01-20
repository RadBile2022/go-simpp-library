package auth_event

import (
	"context"
	"fmt"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/infrastructure"
	"github.com/rabbitmq/amqp091-go"
)

type AuthEventConfig struct {
	QueueName    string
	ConsumerName string

	ExchangeDLX string

	MaxRetryCount int
	RetryDelay    int
}

type AuthEventConsumerMq interface {
	Declare(ctx context.Context) (AuthEventConsumerMq, error)
	Consume() (<-chan amqp091.Delivery, error)
	PublishDelayHeader(body []byte, delay time.Duration, headers amqp091.Table) error
}

type authEventConsumerMq struct {
	authExchangeName string

	rabbit infrastructure.RabbitMq
	config *AuthEventConfig
}

// PublishDelayHeader implements AuthEventConsumerMq.
func (c *authEventConsumerMq) PublishDelayHeader(body []byte, delay time.Duration, headers amqp091.Table) error {
	return c.rabbit.PublishDelayHeader(c.config.QueueName, body, delay, headers)
}

func NewAuthEventConsumer(rabbit infrastructure.RabbitMq, config *AuthEventConfig) AuthEventConsumerMq {
	return &authEventConsumerMq{
		authExchangeName: "auth.events",

		rabbit: rabbit,
		config: config,
	}
}

// Consume implements AuthEventConsumerMq.
func (c *authEventConsumerMq) Consume() (<-chan amqp091.Delivery, error) {
	channel := c.rabbit.GetChannel()

	err := channel.Qos(1, 0, false)
	if err != nil {
		return nil, fmt.Errorf("failed to set QoS: %w", err)
	}

	published, err := channel.
		Consume(
			c.config.QueueName,
			c.config.ConsumerName,
			false,
			false,
			false,
			false,
			nil,
		)
	if err != nil {
		return nil, err
	}
	return published, nil
}

func (c *authEventConsumerMq) Declare(ctx context.Context) (AuthEventConsumerMq, error) {
	err := c.declareExchange(c.authExchangeName, "fanout")
	if err != nil {
		return nil, err
	}

	err = c.declareExchange(c.config.ExchangeDLX, "topic")
	if err != nil {
		return nil, err
	}

	err = c.declareMainQueue(c.config.QueueName, c.config.ExchangeDLX)
	if err != nil {
		return nil, err
	}

	err = c.declareQueueDLX(c.config.QueueName, c.config.ExchangeDLX)
	if err != nil {
		return nil, err
	}

	err = c.bindQueueToDelayedExchange(c.config.QueueName)
	if err != nil {
		return nil, err
	}

	return c, nil
}

func (c *authEventConsumerMq) declareExchange(exchangeName, exchangeType string) error {
	channel := c.rabbit.GetChannel()

	err := channel.ExchangeDeclare(
		exchangeName,
		exchangeType,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare exchange %s: %w", exchangeName, err)
	}

	return nil
}

func (c *authEventConsumerMq) declareMainQueue(queueName string, dlx string) error {
	channel := c.rabbit.GetChannel()

	args := amqp091.Table{
		"x-dead-letter-exchange":    dlx,
		"x-dead-letter-routing-key": "dlx",
	}

	_, err := channel.QueueDeclare(queueName, true, false, false, false, args)
	if err != nil {
		return fmt.Errorf("failed to declare main queue %s: %w", queueName, err)
	}

	err = channel.QueueBind(queueName, "", c.authExchangeName, false, nil)
	if err != nil {
		return fmt.Errorf("failed to bind main queue %s to exchange %s: %w", queueName, c.authExchangeName, err)
	}

	return nil
}

func (c *authEventConsumerMq) bindQueueToDelayedExchange(queueName string) error {
	channel := c.rabbit.GetChannel()

	err := channel.QueueBind(queueName, queueName, "delayed", false, nil)
	if err != nil {
		return fmt.Errorf("failed to bind queue %s to delayed exchange: %w", queueName, err)
	}

	return nil
}

func (c *authEventConsumerMq) declareQueueDLX(queueName string, dlx string) error {
	channel := c.rabbit.GetChannel()
	dlxQueueName := queueName + ".dlx"

	_, err := channel.QueueDeclare(dlxQueueName, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to declare DLX queue %s: %w", dlxQueueName, err)
	}

	err = channel.QueueBind(dlxQueueName, "dlx", dlx, false, nil)
	if err != nil {
		return fmt.Errorf("failed to bind DLX queue %s to DLX %s: %w", dlxQueueName, dlx, err)
	}

	return nil
}
