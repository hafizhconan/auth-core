package service

import (
	"context"
	"time"

	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/internal/repository"
	"github.com/visea-hive/auth-core/internal/request"
	"github.com/visea-hive/auth-core/pkg/messages"
	"gorm.io/gorm"
)

// UserService defines the interface for user-level business operations.
type UserService interface {
	AssignRole(ctx context.Context, actorUUID string, targetUserUUID string, req request.AssignRoleRequest) (model.UserRoleDTO, error)
	RevokeRole(ctx context.Context, actorUUID string, targetUserUUID string, roleID, orgID uint) error
}

type userService struct {
	db           *gorm.DB
	userRepo     repository.UserRepository
	roleRepo     repository.RoleRepository
	userRoleRepo repository.UserRoleRepository
}

// NewUserService creates a new instance of UserService.
func NewUserService(
	db *gorm.DB,
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	userRoleRepo repository.UserRoleRepository,
) UserService {
	return &userService{
		db:           db,
		userRepo:     userRepo,
		roleRepo:     roleRepo,
		userRoleRepo: userRoleRepo,
	}
}

// AssignRole assigns a role to a target user within an organisation.
//
// Flow:
//  1. SELECT users WHERE uuid=targetUserUUID AND status=active   (→ 404 ErrUserNotFound)
//  2. SELECT roles WHERE id=role_id AND deleted_at IS NULL        (→ 404 ErrRoleNotFound)
//  3. Validate role belongs to requested org                      (→ 409 ErrRoleOrgMismatch)
//  4. SELECT user_roles WHERE user_uuid=? AND role_id=? AND org_id=? AND status=active
//     (→ 409 ErrUserRoleAlreadyAssigned)
//  5. INSERT user_roles { user_uuid, role_id, org_id, status=active, expires_at, created_by }
//  6. [TODO] NSService WebSocket push (pending)
//  7. [SKIP] AuditService (pending)
//  8. Return UserRoleDTO → 201
func (s *userService) AssignRole(ctx context.Context, actorUUID string, targetUserUUID string, req request.AssignRoleRequest) (model.UserRoleDTO, error) {
	// --- Step 1: Validate target user (active) ---
	targetUser, err := s.userRepo.GetActiveByUUID(s.db, targetUserUUID)
	if err != nil {
		return model.UserRoleDTO{}, err
	}
	if targetUser == nil {
		return model.UserRoleDTO{}, messages.ErrUserNotFound
	}

	// --- Step 2: Validate role exists ---
	role, err := s.roleRepo.GetActiveByID(s.db, req.RoleID)
	if err != nil {
		return model.UserRoleDTO{}, err
	}
	if role == nil {
		return model.UserRoleDTO{}, messages.ErrRoleNotFound
	}

	// --- Step 3: Role must belong to the requested org ---
	if role.OrgID == nil || *role.OrgID != req.OrgID {
		return model.UserRoleDTO{}, messages.ErrRoleOrgMismatch
	}

	// --- Step 4: Prevent duplicate active assignments ---
	existing, err := s.userRoleRepo.FindActiveAssignment(s.db, targetUserUUID, req.RoleID, req.OrgID)
	if err != nil {
		return model.UserRoleDTO{}, err
	}
	if existing != nil {
		return model.UserRoleDTO{}, messages.ErrUserRoleAlreadyAssigned
	}

	// --- Parse optional expires_at ---
	var expiresAt *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		t, parseErr := time.Parse(time.RFC3339, *req.ExpiresAt)
		if parseErr != nil {
			return model.UserRoleDTO{}, messages.ErrGeneralInvalidInput
		}
		expiresAt = &t
	}

	// --- Resolve actor numeric ID ---
	actor, err := s.userRepo.GetByUUID(s.db, actorUUID)
	if err != nil || actor == nil {
		return model.UserRoleDTO{}, messages.ErrInternalServer
	}

	// --- Step 5: INSERT user_roles ---
	newAssignment := &model.UserRole{
		UserUUID:  targetUserUUID,
		RoleID:    req.RoleID,
		OrgID:     req.OrgID,
		Status:    model.UserRoleStatusActive,
		ExpiresAt: expiresAt,
		CreatedBy: actor.ID,
	}

	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		return s.userRoleRepo.Create(tx, newAssignment)
	})
	if txErr != nil {
		return model.UserRoleDTO{}, messages.ErrGeneralCreated
	}

	// TODO: NSService push — POST /ws/push { user_ids, event: role.assigned, role_id, org_id }
	// SKIP: AuditService POST /audit { actor_id, action=user_role.assigned, target_id=user_id, metadata={...} }

	return model.MapToUserRoleDTO(newAssignment), nil
}

// RevokeRole revokes an active role assignment for a target user within an organisation.
//
// Flow:
//  1. SELECT user_roles WHERE user_uuid=? AND role_id=? AND org_id=? AND status=active
//     (→ 404 ErrUserRoleNotFound)
//  2. UPDATE user_roles SET status=suspended, updated_at=now() WHERE id=?
//  3. [TODO] WSService WebSocket push (pending)
//  4. [SKIP] AuditService (pending)
//  5. Return nil → 204 No Content
func (s *userService) RevokeRole(ctx context.Context, actorUUID string, targetUserUUID string, roleID, orgID uint) error {
	// --- Step 1: Find the active assignment ---
	assignment, err := s.userRoleRepo.FindActiveAssignment(s.db, targetUserUUID, roleID, orgID)
	if err != nil {
		return err
	}
	if assignment == nil {
		return messages.ErrUserRoleNotFound
	}

	// --- Step 2: Revoke inside a transaction ---
	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		return s.userRoleRepo.Revoke(tx, assignment.ID)
	})
	if txErr != nil {
		return messages.ErrGeneralUpdated
	}

	// TODO: WSService WebSocket push (pending)
	// SKIP: AuditService POST /audit { actor_id, action=user_role.revoked, target_id=user_id, metadata={role_id, org_id} }

	return nil
}
