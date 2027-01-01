package worker

import (
	"log"
	"time"

	"github.com/gabbaserasyl123-dev/assignment2/internal/model"
)

func Run(interval time.Duration, stats func() model.Stats, stop <-chan struct{}, done chan<- struct{}) {
	ticker := time.NewTicker(interval)
	defer close(done)
	defer log.Println("worker stopped")
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s := stats()
			log.Printf("requests: %d, keys: %d", s.Requests, s.Keys)
		case <-stop:
			return
		}
	}
}
