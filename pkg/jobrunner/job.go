package jobrunner

import (
	"context"
	"sync"
	"time"
)

type Job interface {
	Setup(ctx context.Context) error
	Execute(ctx context.Context) error
	Name() string
	Timeout() time.Duration
	Cleanup(ctx context.Context)
}

type JobRegistry struct {
	jobs map[string]Job
	mu   sync.RWMutex
}

func NewJobRegistry() *JobRegistry {
	return &JobRegistry{
		jobs: make(map[string]Job),
	}
}

func (r *JobRegistry) Register(job Job) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.jobs[job.Name()] = job
}

func (r *JobRegistry) Get(name string) (Job, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	job, exists := r.jobs[name]
	return job, exists
}

type JobError struct {
	Message string
	JobName string
	Err     error
}

func (e *JobError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}
