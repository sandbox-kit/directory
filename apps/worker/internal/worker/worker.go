package worker

import (
	"context"
	"log"
	"time"
)

// Worker runs background work on an interval until ctx is canceled.
type Worker struct {
	interval time.Duration
}

func New(interval time.Duration) *Worker {
	return &Worker{interval: interval}
}

func (w *Worker) Run(ctx context.Context) error {
	log.Println("worker started")
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("worker stopped")
			return ctx.Err()
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

func (w *Worker) tick(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	log.Println("worker tick")
}