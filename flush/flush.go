package flush

import (
	"context"
	"log"
	"time"

	postgres "github.com/Lcat-Technologies/eardrum-postgres/logs"
	"github.com/Lcat-Technologies/eardrum-prefix/logs"
	"gorm.io/gorm"
)

// RunLogFlusher flushes logs in batches of batchSize (or on interval ticks),
// and flushes whatever remains when ctx is canceled on shutdown.
func RunLogFlusher(ctx context.Context, db *gorm.DB, batchSize int, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	flush := func(force bool) {
		for {
			if !force && logs.Global.Count() < batchSize {
				return
			}

			batch := logs.Global.TakeBatch(batchSize)
			if len(batch) == 0 {
				return
			}

			writeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := postgres.InsertLogsBatch(writeCtx, db, batch)
			cancel()

			if err != nil {
				log.Printf("failed to insert log batch (%d entries): %v", len(batch), err)
				return
			}
		}
	}

	for {
		select {
		case <-ticker.C:
			flush(false)
		case <-ctx.Done():
			flush(true)
			return
		}
	}
}
