package infrastructure

import (
	"fmt"
	"log"
	"log/slog"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/spf13/viper"
)

func NewSentry() {
	viper.SetDefault("SENTRY_ENABLED", false)

	enabled := viper.GetBool("SENTRY_ENABLED")

	if !enabled {
		slog.Warn("Sentry is not enabled, skipping initialization")
		return
	}

	viper.SetDefault("SENTRY_DSN", "")
	viper.SetDefault("SENTRY_ENABLE_TRACKING", false)
	viper.SetDefault("SENTRY_TRACES_SAMPLE_RATE", 1.0)

	dsn := viper.GetString("SENTRY_DSN")
	enableTracking := viper.GetBool("SENTRY_ENABLE_TRACKING")
	sampleRate := viper.GetFloat64("SENTRY_TRACES_SAMPLE_RATE")

	appEnv := viper.GetString("APP_ENV")

	opts := sentry.ClientOptions{
		Dsn:              dsn,
		Debug:            appEnv != "production",
		EnableTracing:    enableTracking,
		TracesSampleRate: sampleRate,
		Environment:      viper.GetString("APP_ENV"),
		SendDefaultPII:   true,
		ServerName:       viper.GetString("APP_SERVICE_NAME"),
		BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			return event
		},
	}

	if appEnv == "production" {
		opts.Release = fmt.Sprintf("%s@%s", viper.GetString("APP_SERVICE_NAME"), viper.GetString("APP_VERSION"))
	}

	err := sentry.Init(opts)
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}
	slog.Info("Sentry initialized successfully")

	// Tambahkan breadcrumb global yang berlaku sepanjang waktu server berjalan
	sentry.AddBreadcrumb(&sentry.Breadcrumb{
		Category:  "init",
		Message:   "Server started and Sentry initialized",
		Level:     sentry.LevelInfo,
		Timestamp: time.Now(),
	})
}
