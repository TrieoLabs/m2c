package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"time"

	"github.com/your-org/m2c/pkg/meta"
)

type Processor struct {
	DB           *sql.DB
	PollInterval time.Duration
	BatchSize    int
	MetaClient   *meta.Client
}

func NewProcessor(db *sql.DB, pollInterval time.Duration, batchSize int, metaClient *meta.Client) *Processor {
	return &Processor{
		DB:           db,
		PollInterval: pollInterval,
		BatchSize:    batchSize,
		MetaClient:   metaClient,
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

	type OutboxItem struct {
		ID        int64
		TenantID  string
		EventType string
		Payload   []byte
	}

	var items []OutboxItem
	for rows.Next() {
		var item OutboxItem
		if err := rows.Scan(&item.ID, &item.TenantID, &item.EventType, &item.Payload); err != nil {
			continue
		}
		items = append(items, item)
	}

	if len(items) == 0 {
		return tx.Commit()
	}

	var ids []int64
	for _, item := range items {
		ids = append(ids, item.ID)

		// Dispatch logic based on event type
		if item.EventType == "whatsapp_template" {
			var payload struct {
				To         string   `json:"to"`
				Template   string   `json:"template"`
				Parameters []string `json:"parameters"`
			}
			if err := json.Unmarshal(item.Payload, &payload); err != nil {
				log.Printf("failed to unmarshal outbox payload for id %d: %v", item.ID, err)
				continue
			}

			if err := p.MetaClient.SendUtilityTemplate(ctx, payload.To, payload.Template, payload.Parameters); err != nil {
				log.Printf("failed to send whatsapp template for id %d: %v", item.ID, err)
				// In a production system, we might mark this as failed or retry
			}
		}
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
