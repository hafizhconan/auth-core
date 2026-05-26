package service

import (
	"context"

	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/internal/repository"
	"gorm.io/gorm"
)

// UserRoleService defines the interface for user-role query operations.
type UserRoleService interface {
	ListRolesForUser(ctx context.Context, userUUID string, orgID *uint, status *string) ([]model.UserRoleItem, error)
	ListUsersForRole(ctx context.Context, roleID uint, orgID *uint, status *string) ([]model.RoleUserItem, error)
}

type userRoleService struct {
	db           *gorm.DB
	userRoleRepo repository.UserRoleRepository
}

// NewUserRoleService creates a new instance of UserRoleService.
func NewUserRoleService(
	db *gorm.DB,
	userRoleRepo repository.UserRoleRepository,
) UserRoleService {
	return &userRoleService{
		db:           db,
		userRoleRepo: userRoleRepo,
	}
}

// ListRolesForUser retrieves all role assignments for the given user UUID.
// Supports optional org_id and status filters (diagram step 4).
func (s *userRoleService) ListRolesForUser(ctx context.Context, userUUID string, orgID *uint, status *string) ([]model.UserRoleItem, error) {
	rows, err := s.userRoleRepo.ListRolesForUser(s.db, userUUID, orgID, status)
	if err != nil {
		return nil, err
	}

	items := make([]model.UserRoleItem, 0, len(rows))
	for _, ur := range rows {
		items = append(items, model.UserRoleItem{
			AssignmentID: ur.ID,
			OrgID:        ur.OrgID,
			Status:       ur.Status,
			ExpiresAt:    ur.ExpiresAt,
			AssignedAt:   ur.CreatedAt,
			Role: model.RoleItem{
				ID:          ur.Role.ID,
				Name:        ur.Role.Name,
				Description: ur.Role.Description,
				IsSystem:    ur.Role.IsSystem,
				OrgID:       ur.Role.OrgID,
			},
		})
	}
	return items, nil
}

// ListUsersForRole retrieves all user assignments for the given role ID.
// Supports optional org_id and status filters (diagram step 6).
func (s *userRoleService) ListUsersForRole(ctx context.Context, roleID uint, orgID *uint, status *string) ([]model.RoleUserItem, error) {
	rows, err := s.userRoleRepo.ListUsersForRole(s.db, roleID, orgID, status)
	if err != nil {
		return nil, err
	}

	items := make([]model.RoleUserItem, 0, len(rows))
	for _, ur := range rows {
		items = append(items, model.RoleUserItem{
			AssignmentID: ur.ID,
			OrgID:        ur.OrgID,
			Status:       ur.Status,
			ExpiresAt:    ur.ExpiresAt,
			AssignedAt:   ur.CreatedAt,
			User: model.UserItem{
				UUID:        ur.User.UUID,
				Email:       ur.User.Email,
				DisplayName: ur.User.DisplayName,
				Status:      string(ur.User.Status),
			},
		})
	}
	return items, nil
}
