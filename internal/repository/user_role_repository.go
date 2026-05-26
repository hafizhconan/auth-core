package repository

import (
	"time"

	"github.com/visea-hive/auth-core/internal/model"
	"gorm.io/gorm"
)

// UserRoleRepository defines the interface for user_roles table operations.
type UserRoleRepository interface {
	GetExpiredAssignments(db *gorm.DB) ([]model.ExpiredUserRoleInfo, error)
	ExpireByID(db *gorm.DB, id uint) error
	ListRolesForUser(db *gorm.DB, userUUID string, orgID *uint, status *string) ([]model.UserRole, error)
	ListUsersForRole(db *gorm.DB, roleID uint, orgID *uint, status *string) ([]model.UserRole, error)
	FindActiveAssignment(db *gorm.DB, userUUID string, roleID, orgID uint) (*model.UserRole, error)
	Create(db *gorm.DB, ur *model.UserRole) error
	Revoke(db *gorm.DB, id uint) error
}

type userRoleRepository struct {
	db *gorm.DB
}

// NewUserRoleRepository creates a new instance of UserRoleRepository.
func NewUserRoleRepository(db *gorm.DB) UserRoleRepository {
	return &userRoleRepository{db: db}
}

// GetExpiredAssignments fetches all active user_role assignments whose
// expires_at has passed (diagram step 2).
//
// Joins: users (target), roles, organizations, users (assigner) to collect
// the data needed for downstream notifications.
func (r *userRoleRepository) GetExpiredAssignments(db *gorm.DB) ([]model.ExpiredUserRoleInfo, error) {
	type row struct {
		ID                  uint
		OrgID               uint
		ExpiresAt           *time.Time
		UserUUID            string
		UserEmail           string
		UserDisplayName     *string
		RoleName            string
		OrgName             string
		AssignerEmail       string
		AssignerDisplayName *string
	}

	var rows []row
	err := db.Raw(`
		SELECT
			ur.id,
			ur.org_id,
			ur.expires_at,
			u.uuid        AS user_uuid,
			u.email       AS user_email,
			u.display_name AS user_display_name,
			r.name        AS role_name,
			o.name        AS org_name,
			a.email       AS assigner_email,
			a.display_name AS assigner_display_name
		FROM user_roles ur
		JOIN users u        ON u.uuid = ur.user_uuid
		JOIN roles r        ON r.id   = ur.role_id
		JOIN organizations o ON o.id  = ur.org_id
		JOIN users a        ON a.id   = ur.created_by
		WHERE ur.status = ?
		  AND ur.expires_at <= ?
	`, model.UserRoleStatusActive, time.Now()).Scan(&rows).Error

	if err != nil {
		return nil, err
	}

	result := make([]model.ExpiredUserRoleInfo, 0, len(rows))
	for _, row := range rows {
		result = append(result, model.ExpiredUserRoleInfo{
			ID:                  row.ID,
			OrgID:               row.OrgID,
			ExpiresAt:           row.ExpiresAt,
			UserUUID:            row.UserUUID,
			UserEmail:           row.UserEmail,
			UserDisplayName:     row.UserDisplayName,
			RoleName:            row.RoleName,
			OrgName:             row.OrgName,
			AssignerEmail:       row.AssignerEmail,
			AssignerDisplayName: row.AssignerDisplayName,
		})
	}
	return result, nil
}

// ExpireByID updates a single user_role row to status = expired (diagram step 4).
func (r *userRoleRepository) ExpireByID(db *gorm.DB, id uint) error {
	return db.Model(&model.UserRole{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     model.UserRoleStatusExpired,
			"updated_at": time.Now(),
		}).Error
}

// ListRolesForUser returns all user_role assignments for a given user UUID,
// with the Role relation preloaded.
// Optional filters: org_id, status (diagram step 4).
func (r *userRoleRepository) ListRolesForUser(db *gorm.DB, userUUID string, orgID *uint, status *string) ([]model.UserRole, error) {
	var results []model.UserRole

	q := db.Preload("Role").Where("user_uuid = ?", userUUID)

	if orgID != nil {
		q = q.Where("org_id = ?", *orgID)
	}
	if status != nil && *status != "" {
		q = q.Where("status = ?", *status)
	}

	if err := q.Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// ListUsersForRole returns all user_role assignments for a given role ID,
// with the User relation preloaded.
// Optional filters: org_id, status (diagram step 6).
func (r *userRoleRepository) ListUsersForRole(db *gorm.DB, roleID uint, orgID *uint, status *string) ([]model.UserRole, error) {
	var results []model.UserRole

	q := db.Preload("User").Where("role_id = ?", roleID)

	if orgID != nil {
		q = q.Where("org_id = ?", *orgID)
	}
	if status != nil && *status != "" {
		q = q.Where("status = ?", *status)
	}

	if err := q.Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// FindActiveAssignment checks whether a role is actively assigned to a user within a specific organisation.
// Returns nil, nil when no matching row exists.
func (r *userRoleRepository) FindActiveAssignment(db *gorm.DB, userUUID string, roleID, orgID uint) (*model.UserRole, error) {
	var ur model.UserRole
	err := db.Where(
		"user_uuid = ? AND role_id = ? AND org_id = ? AND status = ?",
		userUUID, roleID, orgID, model.UserRoleStatusActive,
	).First(&ur).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &ur, nil
}

// Create inserts a new user_roles row.
func (r *userRoleRepository) Create(db *gorm.DB, ur *model.UserRole) error {
	return db.Create(ur).Error
}

// Revoke soft-revokes a user role assignment by setting its status to 'suspended'.
func (r *userRoleRepository) Revoke(db *gorm.DB, id uint) error {
	return db.Model(&model.UserRole{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     model.UserRoleStatusSuspended,
			"updated_at": time.Now(),
		}).Error
}
