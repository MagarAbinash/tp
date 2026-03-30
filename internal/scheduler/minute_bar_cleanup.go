package scheduler

import (
	"centroid-pricing/internal/database"
	"context"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

// MinuteBarCleanupScheduler handles scheduled database cleanup operations
type MinuteBarCleanupScheduler struct {
	cron *cron.Cron
	db   database.Service
}

// NewMinuteBarCleanupScheduler creates a new minute bar cleanup scheduler
func NewMinuteBarCleanupScheduler(db database.Service) *MinuteBarCleanupScheduler {
	return &MinuteBarCleanupScheduler{
		cron: cron.New(),
		db:   db,
	}
}

// Start begins the scheduled database cleanup
// Cron expression: "0 4 * * *" = At 04:00 AM every day
func (s *MinuteBarCleanupScheduler) Start() error {
	// Schedule cleanup at 4:00 AM daily
	_, err := s.cron.AddFunc("0 4 * * *", func() {
		log.Println("[Cleanup Scheduler] Starting scheduled minute bar cleanup...")
		s.Cleanup()
		log.Println("[Cleanup Scheduler] Minute bar cleanup completed")
	})
	if err != nil {
		return err
	}

	s.cron.Start()
	log.Println("[Cleanup Scheduler] Started - will cleanup old minute bars daily at 4:00 AM")
	return nil
}

// Stop stops the scheduler gracefully
func (s *MinuteBarCleanupScheduler) Stop() context.Context {
	return s.cron.Stop()
}

// Cleanup removes minute bars older than yesterday
func (s *MinuteBarCleanupScheduler) Cleanup() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Calculate the start of "yesterday"
	// If today is 2026-03-30, we want to keep 2026-03-30 and 2026-03-29.
	// Data before 2026-03-29 00:00:00 should be deleted.
	cutoff := time.Now().AddDate(0, 0, -1).Truncate(24 * time.Hour)

	if err := s.db.DeleteOldMinuteBars(ctx, cutoff); err != nil {
		log.Printf("[Cleanup Scheduler] Error during cleanup: %v", err)
	}
}
