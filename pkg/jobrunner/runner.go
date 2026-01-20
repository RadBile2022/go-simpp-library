package jobrunner

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/dev-digitalproject/go-simpp-library/pkg/retrier"
)

type JobRunner struct {
	config   JobConfig
	registry *JobRegistry
	retrier  *retrier.Retrier
}

func NewJobRunner(config JobConfig) *JobRunner {
	return &JobRunner{
		config:   config,
		registry: NewJobRegistry(),
		retrier: retrier.NewRetrier(
			retrier.MaxRetries(config.MaxRetries),
			retrier.BaseDelay(config.BaseDelay),
			retrier.MaxDelay(config.MaxDelay),
		),
	}
}

func (jr *JobRunner) RegisterJob(ctx context.Context, job Job) *JobRunner {
	if err := job.Setup(ctx); err != nil {
		slog.Error("Failed to setup job",
			slog.String("jobName", job.Name()),
			slog.Any("error", err))
		return jr
	}

	jr.registry.Register(job)
	slog.Info("Job registered successfully",
		slog.String("jobName", job.Name()))

	return jr
}

func (jr *JobRunner) Run(ctx context.Context, jobName string) int {
	slog.Info("Starting job execution",
		slog.String("jobName", jobName),
		slog.Int("maxRetries", jr.config.MaxRetries))

	job, exists := jr.registry.Get(jobName)
	if !exists {
		err := &JobError{Message: fmt.Sprintf("Unknown job: %s", jobName)}
		slog.Error("Job execution failed",
			slog.String("jobName", jobName),
			slog.Any("error", err))
		return 1
	}
	defer job.Cleanup(context.Background())

	if err := jr.executeJobWithRetry(ctx, job); err != nil {
		slog.Error("Job execution failed",
			slog.String("jobName", jobName),
			slog.Any("error", err))
		return 1
	}
	return 0
}

func (jr *JobRunner) executeJobWithRetry(ctx context.Context, job Job) error {
	handler := func(ctx context.Context, attempt int) error {
		jobCtx, cancel := context.WithTimeout(ctx, job.Timeout())
		defer cancel()

		slog.Info("Executing job",
			slog.String("jobName", job.Name()),
			slog.Int("attempt", attempt))

		return job.Execute(jobCtx)
	}
	return jr.retrier.Execute(ctx, handler)
}
