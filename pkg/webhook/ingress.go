package webhook

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

type IngressHandler struct {
	DB *sql.DB
}

type WebhookPayload struct {
	TenantID    string `json:"tenant_id"`
	CallerPhone string `json:"caller_phone"`
	CallID      string `json:"call_id"`
}

func (h *IngressHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	var payload WebhookPayload
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if payload.TenantID == "" || payload.CallerPhone == "" || payload.CallID == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
	defer cancel()

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var existingID string
	err = tx.QueryRowContext(ctx, `SELECT call_id FROM webhook_events WHERE tenant_id = $1 AND call_id = $2`, payload.TenantID, payload.CallID).Scan(&existingID)
	if err == nil {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"deduplicated"}`)) 
		return
	} else if err != sql.ErrNoRows {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO webhook_events (tenant_id, call_id, payload) VALUES ($1, $2, $3)`, payload.TenantID, payload.CallID, bodyBytes)
	if err != nil {
		http.Error(w, "failed to store event", http.StatusInternalServerError)
		return
	}

	outboxPayload, _ := json.Marshal(payload)
	_, err = tx.ExecContext(ctx, `INSERT INTO outbox_queue (tenant_id, event_type, payload) VALUES ($1, 'missed_call', $2)`, payload.TenantID, outboxPayload)
	if err != nil {
		http.Error(w, "failed to enqueue outbox", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "failed to commit transaction", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(`{"status":"accepted"}`)) 
}
