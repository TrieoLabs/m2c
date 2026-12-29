package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

type Server struct {
	db *sql.DB
}

func NewServer(db *sql.DB) *Server {
	return &Server{db: db}
}

type Lead struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Phone     string    `json:"phone"`
	Status    string    `json:"status"`
	Score     int       `json:"score"`
	Name      *string   `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Analytics struct {
	MissedCalls int `json:"missed_calls"`
	HotLeads    int `json:"hot_leads"`
	TotalLeads  int `json:"total_leads"`
}

type LeadsResponse struct {
	Leads     []Lead    `json:"leads"`
	Analytics Analytics `json:"analytics"`
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/operator/leads", s.handleGetLeads)
	mux.HandleFunc("/api/operator/leads/", s.handleUpdateLeadStatus)
}

func (s *Server) handleGetLeads(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tenantID := r.URL.Query().Get("tenant_id")
	if tenantID == "" {
		tenantID = "default-tenant"
	}

	rows, err := s.db.Query(
		`SELECT id, tenant_id, phone, status, score, name, created_at FROM leads WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT 50`,
		tenantID,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var leads []Lead
	for rows.Next() {
		var l Lead
		var name sql.NullString
		if err := rows.Scan(&l.ID, &l.TenantID, &l.Phone, &l.Status, &l.Score, &name, &l.CreatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if name.Valid {
			l.Name = &name.String
		}
		leads = append(leads, l)
	}

	var analytics Analytics
	_ = s.db.QueryRow(
		`SELECT count(*) FROM leads WHERE tenant_id = $1 AND (status = 'missed' OR status = 'missed_call')`,
		tenantID,
	).Scan(&analytics.MissedCalls)

	_ = s.db.QueryRow(
		`SELECT count(*) FROM leads WHERE tenant_id = $1 AND score >= 70`,
		tenantID,
	).Scan(&analytics.HotLeads)

	_ = s.db.QueryRow(
		`SELECT count(*) FROM leads WHERE tenant_id = $1`,
		tenantID,
	).Scan(&analytics.TotalLeads)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(LeadsResponse{
		Leads:     leads,
		Analytics: analytics,
	})
}

func (s *Server) handleUpdateLeadStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// URL pattern: /api/operator/leads/{id}/status
	path := r.URL.Path
	prefix := "/api/operator/leads/"
	if len(path) <= len(prefix) {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	remainder := path[len(prefix):]
	parts := 0
	leadID := ""
	for i, c := range remainder {
		if c == '/' {
			leadID = remainder[:i]
			parts = i
			break
		}
	}
	if leadID == "" || parts == 0 || remainder[parts+1:] != "status" {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	var req struct {
		TenantID string `json:"tenant_id"`
		Status   string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.TenantID == "" {
		req.TenantID = "default-tenant"
	}

	_, err := s.db.Exec(
		`UPDATE leads SET status = $1 WHERE id = $2 AND tenant_id = $3`,
		req.Status, leadID, req.TenantID,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}
