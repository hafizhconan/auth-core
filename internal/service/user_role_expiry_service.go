package service

import (
	"log/slog"

	"github.com/visea-hive/auth-core/internal/repository"
	"gorm.io/gorm"
)

// UserRoleExpiryService defines the interface for expiring stale role assignments.
type UserRoleExpiryService interface {
	ProcessExpiredRoles() (int, error)
}

type userRoleExpiryService struct {
	db           *gorm.DB
	userRoleRepo repository.UserRoleRepository
}

// NewUserRoleExpiryService creates a new instance of UserRoleExpiryService.
func NewUserRoleExpiryService(
	db *gorm.DB,
	userRoleRepo repository.UserRoleRepository,
) UserRoleExpiryService {
	return &userRoleExpiryService{
		db:           db,
		userRoleRepo: userRoleRepo,
	}
}

// ProcessExpiredRoles finds all active user_role assignments whose expires_at
// has passed and expires them one by one.
//
// Flow (matches sequence diagram):
//  1. SELECT ... JOIN ... WHERE status=active AND expires_at <= now()
//  2. If no rows → return 0 (diagram: 200 { expired: 0 })
//  3. For each row (loop):
//     a. UPDATE user_roles SET status=expired, updated_at=now() WHERE id=?
//     b. [TODO] WSService push (pending)
//     c. [TODO] NotificationService — notify user (template: role_expired)
//     d. [TODO] NotificationService — notify assigner (template: role_expired_assigner)
//     e. [SKIP] AuditService
//  4. Return total expired count
func (s *userRoleExpiryService) ProcessExpiredRoles() (int, error) {
	// --- Step 1: Fetch expired assignments ---
	assignments, err := s.userRoleRepo.GetExpiredAssignments(s.db)
	if err != nil {
		return 0, err
	}

	// --- Step 2: Nothing to expire ---
	if len(assignments) == 0 {
		return 0, nil
	}

	// --- Step 3: Process each expired assignment ---
	count := 0
	for _, a := range assignments {
		// Step 3a: UPDATE status = expired
		if err := s.userRoleRepo.ExpireByID(s.db, a.ID); err != nil {
			slog.Error("UserRoleExpiry: failed to expire assignment",
				"user_role_id", a.ID,
				"user_uuid", a.UserUUID,
				"error", err,
			)
			continue // best-effort: process remaining rows
		}

		slog.Info("UserRoleExpiry: expired assignment",
			"user_role_id", a.ID,
			"user_uuid", a.UserUUID,
			"role_name", a.RoleName,
			"org_name", a.OrgName,
		)

		count++

		// TODO: WSService push — POST /ws/push { user_ids, event: role.expired, role_name, org_name }

		// TODO: NotificationService — notify target user
		// POST /notify {
		//   to:       a.UserEmail,
		//   template: "role_expired",
		//   data:     { role_name: a.RoleName, org_name: a.OrgName, expired_at: a.ExpiresAt },
		// }

		// TODO: NotificationService — notify assigner
		// POST /notify {
		//   to:       a.AssignerEmail,
		//   template: "role_expired_assigner",
		//   data:     { user_name: a.UserDisplayName, role_name: a.RoleName, org_name: a.OrgName },
		// }

		// SKIP: AuditService
		// POST /audit { action=user_role.expired, target_id=user_uuid, metadata={role_id, org_id} }
	}

	return count, nil
}
