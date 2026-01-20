package log

import (
	"context"
	"log/slog"
	"os"
)

func InitLog(ctx context.Context) {
	loggerOpts := slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &loggerOpts))
	slog.SetDefault(logger)
}
