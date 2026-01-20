package integration_log

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/infrastructure"
	"github.com/dev-digitalproject/go-simpp-library/pkg/batch"
)

type Entry struct {
	UserID     uint      `json:"user_id"`
	Timestamp  time.Time `json:"timestamp"`
	ActionType string    `json:"action_type"`

	Provider string `json:"provider"`
	Request  any    `json:"request"`
	Response any    `json:"response"`

	RequestIP        string `json:"request_ip"`
	RequestUserAgent string `json:"request_user_agent"`
	RequestEndpoint  string `json:"request_endpoint"`
}

func New(infra infrastructure.RabbitMq, bufferSize int) *Logger {
	bp := batch.NewBatchProcess[Entry](
		"integration_log",
		bufferSize,
	)
	logger := &Logger{
		rmq: infra,
		bp:  bp,
	}
	bp.Start(logger.insertBatch)
	return logger
}

type Logger struct {
	rmq infrastructure.RabbitMq
	bp  *batch.BatchProcess[Entry]
}

func (l *Logger) Shutdown() {
	l.bp.Shutdown()
}

func (l *Logger) insertBatch(entries []Entry) {
	if len(entries) == 0 {
		return
	}
	bodyBytes, err := json.Marshal(entries)
	if err != nil {
		slog.Error("Logger: failed to marshal log entry.", slog.Any("error", err))
		return
	}
	if err := l.rmq.Publish("integration_log.exchange", "integration_log.routing", bodyBytes); err != nil {
		slog.Error("Logger: failed to publish log entry.", slog.Any("error", err))
		return
	}
}

func (l *Logger) Log(ctx context.Context, entry Entry) {
	l.bp.AddEntry(entry)
}
