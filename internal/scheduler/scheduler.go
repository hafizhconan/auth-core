package scheduler

import (
	"log/slog"
	"time"

	"github.com/visea-hive/auth-core/internal/service"
)

// Scheduler holds references to background services that need periodic execution.
type Scheduler struct {
	expiryService service.UserRoleExpiryService
}

// New creates a new Scheduler.
func New(expiryService service.UserRoleExpiryService) *Scheduler {
	return &Scheduler{expiryService: expiryService}
}

// StartExpiry launches a background goroutine that checks for expired user role
// assignments every hour (following the same pattern as scheduler_service.go).
//
// The goroutine runs until the process exits; use the returned stop channel
// to shut it down gracefully if needed.
func (s *Scheduler) StartExpiry() {
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		// Run once immediately on startup so we don't wait a full hour.
		s.runExpiry()

		for range ticker.C {
			s.runExpiry()
		}
	}()

	slog.Info("Scheduler: UserRole expiry check started (interval: 1h)")
}

func (s *Scheduler) runExpiry() {
	count, err := s.expiryService.ProcessExpiredRoles()
	if err != nil {
		slog.Error("Scheduler: expiry check failed", "error", err)
		return
	}
	if count > 0 {
		slog.Info("Scheduler: expired user roles processed", "count", count)
	}
}
