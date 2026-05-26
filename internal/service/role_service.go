package service

import (
	"context"
	"fmt"

	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/internal/repository"
	"github.com/visea-hive/auth-core/internal/request"
	"github.com/visea-hive/auth-core/pkg/datatable"
	"github.com/visea-hive/auth-core/pkg/messages"
	"gorm.io/gorm"
)

// ErrActiveAssignments is returned when a role still has active user assignments.
// It carries the count so the handler can include it in the 409 response body.
type ErrActiveAssignments struct {
	Count int64
}

func (e *ErrActiveAssignments) Error() string {
	return fmt.Sprintf("role has active assignments, count: %d", e.Count)
}

// RoleService defines the interface for role business operations.
type RoleService interface {
	CreateRole(ctx context.Context, actorUUID string, req request.CreateRoleRequest) (model.RoleDTO, error)
	UpdateRole(ctx context.Context, actorUUID string, roleID uint, req request.UpdateRoleRequest) (model.RoleDTO, error)
	DeleteRole(ctx context.Context, actorUUID string, roleID uint) error
	GetAll(dtReq *datatable.Request) ([]model.Role, int64, int64, error)
	GetByID(roleID uint) (model.RoleDTO, error)
}

type roleService struct {
	db       *gorm.DB
	userRepo repository.UserRepository
	orgRepo  repository.OrganizationRepository // needed by CreateRole
	roleRepo repository.RoleRepository
}

// NewRoleService creates a new instance of RoleService.
func NewRoleService(
	db *gorm.DB,
	userRepo repository.UserRepository,
	orgRepo repository.OrganizationRepository,
	roleRepo repository.RoleRepository,
) RoleService {
	return &roleService{
		db:       db,
		userRepo: userRepo,
		orgRepo:  orgRepo,
		roleRepo: roleRepo,
	}
}

// CreateRole creates a new role scoped to an organisation.
//
// Flow:
//  1. SELECT organizations WHERE id=org_id AND status=active    (→ 404 ErrOrganizationNotFound)
//  2. SELECT roles WHERE name=? AND org_id=? AND deleted_at IS NULL  (→ 409 ErrRoleNameTaken)
//  3. Resolve actor numeric ID from UUID for created_by field
//  4. INSERT roles { name, description, org_id, is_system=false, created_by }
//  5. Return RoleDTO with 201
func (s *roleService) CreateRole(ctx context.Context, actorUUID string, req request.CreateRoleRequest) (model.RoleDTO, error) {
	// --- Step 1: Validate org exists and is active ---
	org, err := s.orgRepo.GetActiveByID(s.db, req.OrgID)
	if err != nil {
		return model.RoleDTO{}, err
	}
	if org == nil {
		return model.RoleDTO{}, messages.ErrOrganizationNotFound
	}

	// --- Step 2: Check for duplicate role name in this org ---
	existing, err := s.roleRepo.FindByNameAndOrg(s.db, req.Name, req.OrgID)
	if err != nil {
		return model.RoleDTO{}, err
	}
	if existing != nil {
		return model.RoleDTO{}, messages.ErrRoleNameTaken
	}

	// --- Step 3: Resolve actor numeric ID from UUID ---
	actor, err := s.userRepo.GetByUUID(s.db, actorUUID)
	if err != nil || actor == nil {
		return model.RoleDTO{}, messages.ErrInternalServer
	}

	// --- Step 4: INSERT role inside a transaction ---
	newRole := &model.Role{
		Name:        req.Name,
		Description: req.Description,
		OrgID:       &req.OrgID,
		IsSystem:    false,
		CreatedBy:   actor.ID,
	}

	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		return s.roleRepo.Create(tx, newRole)
	})
	if txErr != nil {
		return model.RoleDTO{}, messages.ErrGeneralCreated
	}

	// SKIP: AuditService — pending future iteration.

	return model.MapToRoleDTO(newRole), nil
}

// UpdateRole updates the name and/or description of an existing role.
//
// Flow:
//  1. SELECT roles WHERE id=? AND deleted_at IS NULL           (→ 404 ErrRoleNotFound)
//  2. If is_system=true → 403 ErrRoleIsSystem
//  3. opt — if name is changing:
//     SELECT roles WHERE name=? AND org_id=role.org_id AND id!=role.id AND deleted_at IS NULL
//     (→ 409 ErrRoleNameTaken)
//  4. UPDATE roles SET name, description, updated_at, updated_by WHERE id=?
//  5. Return updated RoleDTO with 200
func (s *roleService) UpdateRole(ctx context.Context, actorUUID string, roleID uint, req request.UpdateRoleRequest) (model.RoleDTO, error) {
	// --- Step 1: Fetch role ---
	role, err := s.roleRepo.GetActiveByID(s.db, roleID)
	if err != nil {
		return model.RoleDTO{}, err
	}
	if role == nil {
		return model.RoleDTO{}, messages.ErrRoleNotFound
	}

	// --- Step 2: Reject system roles ---
	if role.IsSystem {
		return model.RoleDTO{}, messages.ErrRoleIsSystem
	}

	// --- Step 3 (opt): Duplicate name check (only if name is changing) ---
	if req.Name != nil && *req.Name != role.Name && role.OrgID != nil {
		conflict, err := s.roleRepo.FindByNameAndOrgExcluding(s.db, *req.Name, *role.OrgID, role.ID)
		if err != nil {
			return model.RoleDTO{}, err
		}
		if conflict != nil {
			return model.RoleDTO{}, messages.ErrRoleNameTaken
		}
	}

	// --- Step 4: Resolve actor numeric ID ---
	actor, err := s.userRepo.GetByUUID(s.db, actorUUID)
	if err != nil || actor == nil {
		return model.RoleDTO{}, messages.ErrInternalServer
	}

	// Apply changes (only provided fields)
	if req.Name != nil {
		role.Name = *req.Name
	}
	if req.Description != nil {
		role.Description = req.Description
	}
	role.UpdatedBy = &actor.ID

	// --- Step 5: UPDATE inside a transaction ---
	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		return s.roleRepo.Update(tx, role)
	})
	if txErr != nil {
		return model.RoleDTO{}, messages.ErrGeneralUpdated
	}

	// SKIP: AuditService — pending future iteration.

	return model.MapToRoleDTO(role), nil
}

// DeleteRole soft-deletes a role and cascades to related tables inside a transaction.
//
// Flow:
//  1. SELECT roles WHERE id=? AND deleted_at IS NULL             (→ 404 ErrRoleNotFound)
//  2. If is_system=true → 403 ErrRoleIsSystem
//  3. SELECT COUNT(*) FROM user_roles WHERE role_id=? AND status=active
//     (→ 409 ErrActiveAssignments if count > 0)
//  4. SELECT DISTINCT user_uuid FROM user_roles WHERE role_id=?  (for WSService)
//  5. BEGIN TRANSACTION
//     a. DELETE role_permissions WHERE role_id=?
//     b. UPDATE user_roles SET status=suspended WHERE role_id=?
//     c. UPDATE roles SET deleted_at=now(), deleted_by=? WHERE id=?
//  6. COMMIT → 204 No Content
func (s *roleService) DeleteRole(ctx context.Context, actorUUID string, roleID uint) error {
	// --- Step 1: Fetch role ---
	role, err := s.roleRepo.GetActiveByID(s.db, roleID)
	if err != nil {
		return err
	}
	if role == nil {
		return messages.ErrRoleNotFound
	}

	// --- Step 2: Reject system roles ---
	if role.IsSystem {
		return messages.ErrRoleIsSystem
	}

	// --- Step 3: Guard — no active assignments allowed ---
	count, err := s.roleRepo.CountActiveAssignments(s.db, roleID)
	if err != nil {
		return err
	}
	if count > 0 {
		return &ErrActiveAssignments{Count: count}
	}

	// --- Step 4: Collect affected users (for future WSService push) ---
	affectedUUIDs, err := s.roleRepo.GetAffectedUserUUIDs(s.db, roleID)
	if err != nil {
		return err
	}
	// TODO: WSService push — POST /ws/push { user_ids: affectedUUIDs, event: role.deleted, role_id }
	_ = affectedUUIDs

	// --- Resolve actor numeric ID for deleted_by field ---
	actor, err := s.userRepo.GetByUUID(s.db, actorUUID)
	if err != nil || actor == nil {
		return messages.ErrInternalServer
	}
	role.DeletedBy = &actor.ID

	// --- Steps 5–6: Cascade delete inside a transaction ---
	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		return s.roleRepo.Delete(tx, role)
	})
	if txErr != nil {
		return messages.ErrGeneralDeleted
	}

	// SKIP: AuditService — pending future iteration.

	return nil
}

func (s *roleService) GetAll(dtReq *datatable.Request) ([]model.Role, int64, int64, error) {
	return s.roleRepo.GetAll(s.db, dtReq)
}

func (s *roleService) GetByID(roleID uint) (model.RoleDTO, error) {
	role, err := s.roleRepo.GetActiveByID(s.db, roleID)
	if err != nil {
		return model.RoleDTO{}, err
	}
	if role == nil {
		return model.RoleDTO{}, messages.ErrRoleNotFound
	}
	return model.MapToRoleDTO(role), nil
}