package activitylog

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/infrastructure"
	"github.com/dev-digitalproject/go-simpp-library/pkg/batch"
)

type ActivityLogEntry struct {
	UserID     uint      `json:"user_id"`
	ActionType string    `json:"action_type"`
	Timestamp  time.Time `json:"timestamp"`

	Metadata any `json:"metadata"`

	RequestIP        string `json:"request_ip"`
	RequestUserAgent string `json:"request_user_agent"`
	RequestEndpoint  string `json:"request_endpoint"`
}

func NewActivityLogger(infra infrastructure.RabbitMq, bufferSize int) *ActivityLogger {
	bp := batch.NewBatchProcess[ActivityLogEntry](
		"activity_log",
		bufferSize,
	)
	logger := &ActivityLogger{
		rmq: infra,
		bp:  bp,
	}
	bp.Start(logger.insertBatch)
	return logger
}

type ActivityLogger struct {
	rmq infrastructure.RabbitMq
	bp  *batch.BatchProcess[ActivityLogEntry]
}

func (l *ActivityLogger) Shutdown() {
	slog.Info("ActivityLogger: shutting down...")
	l.bp.Shutdown()
}

func (l *ActivityLogger) insertBatch(entries []ActivityLogEntry) {
	if len(entries) == 0 {
		return
	}
	bodyBytes, err := json.Marshal(entries)
	if err != nil {
		slog.Error("ActivityLogger: failed to marshal log entry.", slog.Any("error", err))
		return
	}
	if err := l.rmq.Publish("activity_log.exchange", "activity_log.routing", bodyBytes); err != nil {
		slog.Error("ActivityLogger: failed to publish log entry.", slog.Any("error", err))
		return
	}
}

func (l *ActivityLogger) Log(ctx context.Context, entry ActivityLogEntry) {
	l.bp.AddEntry(entry)
}
