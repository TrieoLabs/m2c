package outbox

import (
	"context"
	"database/sql"
	"log"
	"time"
)

type Processor struct {
	DB            *sql.DB
	PollInterval  time.Duration
	BatchSize     int
}

func NewProcessor(db *sql.DB, pollInterval time.Duration, batchSize int) *Processor {
	return &Processor{
		DB:           db,
		PollInterval: pollInterval,
		BatchSize:    batchSize,
	}
}

func (p *Processor) Start(ctx context.Context) {
	ticker := time.NewTicker(p.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := p.processBatch(ctx); err != nil {
				log.Printf("outbox processing error: %v", err)
			}
		}
	}
}

func (p *Processor) processBatch(ctx context.Context) error {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT id, tenant_id, event_type, payload 
		FROM outbox_queue 
		WHERE processed_at IS NULL 
		ORDER BY created_at ASC 
		LIMIT $1 
		FOR UPDATE SKIP LOCKED
	`, p.BatchSize)
	if err != nil {
		return err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		var tenantID, eventType string
		var payload []byte
		if err := rows.Scan(&id, &tenantID, &eventType, &payload); err != nil {
			continue
		}
		ids = append(ids, id)
	}

	if len(ids) == 0 {
		return tx.Commit()
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE outbox_queue 
		SET processed_at = NOW() 
		WHERE id = ANY($1)
	`, ids)
	if err != nil {
		return err
	}

	return tx.Commit()
}
