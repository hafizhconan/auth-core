package service

import (
	"context"

	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/internal/repository"
	"github.com/visea-hive/auth-core/pkg/messages"
	"gorm.io/gorm"
)

// RolePermissionService defines the interface for role-permission business operations.
type RolePermissionService interface {
	AssignPermission(ctx context.Context, actorUUID string, roleID, permissionID uint) (model.RolePermissionDTO, error)
	UnassignPermission(ctx context.Context, actorUUID string, roleID, permissionID uint) ([]uint, error)
}

type rolePermissionService struct {
	db       *gorm.DB
	userRepo repository.UserRepository
	roleRepo repository.RoleRepository
	permRepo repository.PermissionRepository
	rolePerm repository.RolePermissionRepository
}

// NewRolePermissionService creates a new instance of RolePermissionService.
func NewRolePermissionService(
	db *gorm.DB,
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	permRepo repository.PermissionRepository,
	rolePerm repository.RolePermissionRepository,
) RolePermissionService {
	return &rolePermissionService{
		db:       db,
		userRepo: userRepo,
		roleRepo: roleRepo,
		permRepo: permRepo,
		rolePerm: rolePerm,
	}
}

// AssignPermission assigns a permission to a role.
//
// Flow (matches sequence diagram):
//  1. SELECT roles WHERE id=role_id AND deleted_at IS NULL       (→ 404 ErrRoleNotFound)
//  2. SELECT permissions WHERE id=permission_id                  (→ 404 ErrPermissionNotFound)
//  3. If permission.IsDeprecated                                 (→ 409 ErrPermissionDeprecated)
//  4. SELECT role_permissions WHERE role_id=? AND permission_id=?(→ 409 ErrPermissionAlreadyAssigned)
//  5. INSERT role_permissions { role_id, permission_id, created_by }
//  6. SELECT DISTINCT user_uuid FROM user_roles WHERE role_id=? AND status=active (for WSService)
//  7. [TODO] WSService push (pending)
//  8. [SKIP] AuditService (pending)
//  9. Return RolePermissionDTO → 201
func (s *rolePermissionService) AssignPermission(ctx context.Context, actorUUID string, roleID, permissionID uint) (model.RolePermissionDTO, error) {
	// --- Step 1: Validate role ---
	role, err := s.roleRepo.GetActiveByID(s.db, roleID)
	if err != nil {
		return model.RolePermissionDTO{}, err
	}
	if role == nil {
		return model.RolePermissionDTO{}, messages.ErrRoleNotFound
	}

	// --- Step 2: Validate permission ---
	perm, err := s.permRepo.GetByID(s.db, permissionID)
	if err != nil {
		return model.RolePermissionDTO{}, err
	}
	if perm == nil {
		return model.RolePermissionDTO{}, messages.ErrPermissionNotFound
	}

	// --- Step 3: Reject deprecated permissions ---
	if perm.IsDeprecated {
		return model.RolePermissionDTO{}, messages.ErrPermissionDeprecated
	}

	// --- Step 4: Check for duplicate assignment ---
	existing, err := s.rolePerm.FindAssignment(s.db, roleID, permissionID)
	if err != nil {
		return model.RolePermissionDTO{}, err
	}
	if existing != nil {
		return model.RolePermissionDTO{}, messages.ErrPermissionAlreadyAssigned
	}

	// --- Resolve actor numeric ID ---
	actor, err := s.userRepo.GetByUUID(s.db, actorUUID)
	if err != nil || actor == nil {
		return model.RolePermissionDTO{}, messages.ErrInternalServer
	}

	// --- Step 5: INSERT role_permissions ---
	newAssignment := &model.RolePermission{
		RoleID:       roleID,
		PermissionID: permissionID,
		CreatedBy:    actor.ID,
	}

	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		return s.rolePerm.Create(tx, newAssignment)
	})
	if txErr != nil {
		return model.RolePermissionDTO{}, messages.ErrGeneralCreated
	}

	// --- Step 6: Collect affected user UUIDs (for WSService) ---
	affectedUUIDs, err := s.rolePerm.GetActiveUserUUIDs(s.db, roleID)
	if err != nil {
		// Non-fatal — proceed even if we can't get the list
		affectedUUIDs = []string{}
	}
	// TODO: WSService push — POST /ws/push { user_ids: affectedUUIDs, event: permission.granted, permission_id, role_id }
	_ = affectedUUIDs

	// SKIP: AuditService POST /audit { actor_id, action=role.permission_assigned, target_id=role_id, metadata={permission_id} }
	// Will be implemented in a future iteration.

	return model.MapToRolePermissionDTO(newAssignment), nil
}

func (s *rolePermissionService) UnassignPermission(ctx context.Context, actorUUID string, roleID, permissionID uint) ([]uint, error) {
	role, err := s.roleRepo.GetActiveByID(s.db, roleID)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, messages.ErrRoleNotFound
	}

	perm, err := s.permRepo.GetByID(s.db, permissionID)
	if err != nil {
		return nil, err
	}
	if perm == nil {
		return nil, messages.ErrPermissionNotFound
	}

	existing, err := s.rolePerm.FindAssignment(s.db, roleID, permissionID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, messages.ErrRolePermissionNotFound
	}

	affectedUsers, err := s.rolePerm.GetAffectedUserIDs(s.db, roleID)
	if err != nil {
		affectedUsers = []uint{}
	}

	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		return s.rolePerm.Delete(tx, roleID, permissionID)
	})
	if txErr != nil {
		return nil, messages.ErrGeneralDeleted
	}

	return affectedUsers, nil
}
