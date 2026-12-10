package discovery

import (
	"context"
	"log"
	"time"
)

// Discovery runs background discovery work on an interval until ctx is canceled.
type Discovery struct {
	interval time.Duration
}

func New(interval time.Duration) *Discovery {
	return &Discovery{interval: interval}
}

func (d *Discovery) Run(ctx context.Context) error {
	log.Println("discovery started")
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("discovery stopped")
			return ctx.Err()
		case <-ticker.C:
			d.tick(ctx)
		}
	}
}

func (d *Discovery) tick(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	log.Println("discovery tick")
}