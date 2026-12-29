package webhook

import (
	"encoding/json"
	"net/http"

	"github.com/your-org/m2c/pkg/rules"
)

type WhatsAppWebhookPayload struct {
	Entry []struct {
		Changes []struct {
			Value struct {
				Messages []struct {
					From string `json:"from"`
					Text struct {
						Body string `json:"body"`
					} `json:"text"`
				} `json:"messages"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

type ProcessedMessage struct {
	Sender string
	Body   string
	Score  rules.LeadScore
}

func ParseWhatsAppInbound(r *http.Request) ([]ProcessedMessage, error) {
	var payload WhatsAppWebhookPayload
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&payload); err != nil {
		return nil, err
	}

	var results []ProcessedMessage
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			for _, msg := range change.Value.Messages {
				score := rules.ScoreMessage(msg.Text.Body)
				results = append(results, ProcessedMessage{
					Sender: msg.From,
					Body:   msg.Text.Body,
					Score:  score,
				})
			}
		}
	}

	return results, nil
}

func HandleWhatsAppInbound(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	messages, err := ParseWhatsAppInbound(r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// In a full implementation, we would persist these messages or trigger further logic.
	// For now, we just acknowledge receipt.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "ok",
		"count":    len(messages),
		"messages": messages,
	})
}
