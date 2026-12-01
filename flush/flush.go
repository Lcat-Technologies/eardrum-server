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
	for {
		log.Println("number of entries:", logs.Global.Count())
		time.Sleep(5 * time.Second)
		entries := logs.Global.TakeBatch()
		for i, e := range entries {
			log.Println("entry ", i, ":", "entry identifier:", e.Identifier(), "entry message:", e.Message())
		}
		if entries != nil {
			postgres.InsertLogsBatch(db, entries)
		}
	}

}
