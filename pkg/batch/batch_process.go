package batch

import (
	"log/slog"
	"sync"
	"time"
)

func NewBatchProcess[T comparable](name string, bufferSize ...int) *BatchProcess[T] {
	bz := 100 // Default buffer size
	if len(bufferSize) > 0 {
		bz = bufferSize[0]
	}

	logger := slog.Default()
	if name != "" {
		logger = slog.With(
			slog.Group(
				"batch_process",
				slog.String("name", name),
				slog.Int("buffer_size", bz),
			),
		)
	} else {
		logger.Warn("BatchProcess: created without name")
	}

	bp := &BatchProcess[T]{
		entryChan:    make(chan T, bz),
		shutdownChan: make(chan struct{}),

		batchSize: bz,
		name:      name,
		logger:    logger,
	}

	return bp
}

type BatchProcess[T comparable] struct {
	name string // Optional name for the batch process

	entryChan    chan T
	shutdownChan chan struct{}

	batchSize int // Size of the batch to process at once, can be adjusted

	logger *slog.Logger // Optional logger, can be set externally

	wg sync.WaitGroup
}

func (bp *BatchProcess[T]) Shutdown() {
	bp.logger.Debug("BatchProcess: shutting down")

	close(bp.shutdownChan)
	bp.wg.Wait()
}

func (bp *BatchProcess[T]) AddEntry(entry T) {
	select {
	case bp.entryChan <- entry:
	case <-bp.shutdownChan:
		bp.logger.Warn("BatchProcess: cannot add entry, shutting down")
		return
	}
}

func (bp *BatchProcess[T]) Start(processFunc func([]T)) {
	bp.wg.Add(1)

	go bp.process(processFunc)
}

func (bp *BatchProcess[T]) process(processFunc func([]T)) {
	defer bp.wg.Done()

	const maxWait = 5 // seconds

	var batch []T
	ticker := time.NewTicker(maxWait * time.Second)
	defer ticker.Stop()

	bp.logger.Info("BatchProcess: starting processing loop")

	for {
		select {
		case entry := <-bp.entryChan:
			batch = append(batch, entry)
			if len(batch) >= bp.batchSize {
				processFunc(batch)
				batch = batch[:0]
			}

		case <-ticker.C:
			if len(batch) > 0 {
				processFunc(batch)
				batch = batch[:0]
			}

		case <-bp.shutdownChan:
			// Process current batch if any
			if len(batch) > 0 {
				processFunc(batch)
				batch = batch[:0]
			}

			// Drain remaining entries from channel
			bp.logger.Info("BatchProcess: draining remaining entries", slog.Int("remaining", len(bp.entryChan)))
			for {
				select {
				case entry := <-bp.entryChan:
					batch = append(batch, entry)
					if len(batch) >= bp.batchSize {
						processFunc(batch)
						batch = batch[:0]
					}
				default:
					// No more entries in the channel
					if len(batch) > 0 {
						processFunc(batch)
					}
					bp.logger.Info("BatchProcess: shutdown complete")
					return
				}
			}
		}
	}
}
