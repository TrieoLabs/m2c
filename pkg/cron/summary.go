package cron

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/your-org/m2c/pkg/meta"
)

type SummaryCron struct {
	db *sql.DB
}

func NewSummaryCron(db *sql.DB) *SummaryCron {
	return &SummaryCron{db: db}
}

func (s *SummaryCron) Start(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			s.RunDailySummary()
		}
	}()
}

func (s *SummaryCron) RunDailySummary() {
	log.Println("Running daily clinic summary cron job...")
	if s.db == nil {
		log.Println("Database connection is nil for summary cron")
		return
	}
	rows, err := s.db.Query(`SELECT id, name FROM tenants`)
	if err != nil {
		log.Printf("Failed to query tenants for summary: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var tenantID, name string
		if err := rows.Scan(&tenantID, &name); err != nil {
			continue
		}
		log.Printf("Generating summary for tenant: %s (%s)", name, tenantID)
		
		var apptsCount int
		err := s.db.QueryRow(`SELECT COUNT(*) FROM appointments WHERE tenant_id = $1 AND date_trunc('day', appointment_time) = date_trunc('day', NOW())`, tenantID).Scan(&apptsCount)
		if err != nil {
			log.Printf("Failed to count appointments for tenant %s: %v", tenantID, err)
			apptsCount = 0
		}

	summaryMsg := fmt.Sprintf("Daily Clinic Summary: %s - Total appointments today (%s): %d", name, time.Now().Format("2006-01-02"), apptsCount)
		
		client := meta.NewClient()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err = client.SendUtilityTemplate(ctx, tenantID, "clinic_daily_summary", []string{summaryMsg})
		cancel()
		if err != nil {
			log.Printf("Failed to dispatch daily summary for tenant %s: %v", tenantID, err)
		}
	}
}
