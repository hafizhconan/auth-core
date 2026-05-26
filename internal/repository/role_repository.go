package repository

import (
	"time" // ← needed by Delete (v0.0.1)

	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/pkg/datatable"
	"gorm.io/gorm"
)

// RoleRepository defines the interface for role-related database operations.
type RoleRepository interface {
	GetAll(db *gorm.DB, dtReq *datatable.Request) ([]model.Role, int64, int64, error)
	GetActiveByID(db *gorm.DB, id uint) (*model.Role, error)

	// From BL-0126 (Create Role)
	FindByNameAndOrg(db *gorm.DB, name string, orgID uint) (*model.Role, error)
	Create(db *gorm.DB, role *model.Role) error

	// From v0.0.1 (Update / Delete Role)
	FindByNameAndOrgExcluding(db *gorm.DB, name string, orgID uint, excludeID uint) (*model.Role, error)
	Update(db *gorm.DB, role *model.Role) error
	CountActiveAssignments(db *gorm.DB, roleID uint) (int64, error)
	GetAffectedUserUUIDs(db *gorm.DB, roleID uint) ([]string, error)
	Delete(db *gorm.DB, role *model.Role) error
}

type roleRepository struct {
	db *gorm.DB
}

// NewRoleRepository creates a new instance of RoleRepository.
func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) GetAll(db *gorm.DB, dtReq *datatable.Request) ([]model.Role, int64, int64, error) {
	query := db.Model(&model.Role{})

	var totalData int64
	if err := query.Count(&totalData).Error; err != nil {
		return nil, 0, 0, err
	}

	query = dtReq.ApplySearch(query)

	var totalFiltered int64
	if err := query.Count(&totalFiltered).Error; err != nil {
		return nil, 0, 0, err
	}

	query = dtReq.ApplyPaginationAndSort(query)

	var roles []model.Role
	if err := query.Where("deleted_at IS NULL").Find(&roles).Error; err != nil {
		return nil, 0, 0, err
	}

	return roles, totalData, totalFiltered, nil
}

// GetActiveByID fetches a role by ID that has not been soft-deleted.
// Returns nil, nil when the role does not exist.
func (r *roleRepository) GetActiveByID(db *gorm.DB, id uint) (*model.Role, error) {
	var role model.Role
	if err := db.Where("id = ? AND deleted_at IS NULL", id).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

// FindByNameAndOrg checks whether a role with the given name already exists
// in the specified organisation (and has not been soft-deleted).
// Returns nil, nil when no matching row is found.
func (r *roleRepository) FindByNameAndOrg(db *gorm.DB, name string, orgID uint) (*model.Role, error) {
	var role model.Role
	if err := db.Where("name = ? AND org_id = ? AND deleted_at IS NULL", name, orgID).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

// Create inserts a new role row.
func (r *roleRepository) Create(db *gorm.DB, role *model.Role) error {
	return db.Create(role).Error
}

// FindByNameAndOrgExcluding checks for a duplicate role name in the same organisation,
// excluding the role being updated (to allow updating a role with no name change).
//
// Query: SELECT roles WHERE name=? AND org_id=? AND id!=? AND deleted_at IS NULL
// Returns nil, nil when no conflict is found.
func (r *roleRepository) FindByNameAndOrgExcluding(db *gorm.DB, name string, orgID uint, excludeID uint) (*model.Role, error) {
	var role model.Role
	if err := db.Where(
		"name = ? AND org_id = ? AND id != ? AND deleted_at IS NULL",
		name, orgID, excludeID,
	).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

// Update persists changes to an existing role.
// Only the Name, Description, UpdatedAt, and UpdatedBy fields are written.
func (r *roleRepository) Update(db *gorm.DB, role *model.Role) error {
	return db.Model(role).Select("name", "description", "updated_by").Updates(role).Error
}

// CountActiveAssignments returns the number of active user_roles rows for the given role.
// Used to guard against deleting a role with live assignments.
func (r *roleRepository) CountActiveAssignments(db *gorm.DB, roleID uint) (int64, error) {
	var count int64
	if err := db.Model(&model.UserRole{}).
		Where("role_id = ? AND status = ?", roleID, model.UserRoleStatusActive).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// GetAffectedUserUUIDs returns the distinct user_uuid values of every user that
// currently has (or had) an assignment for this role.
// Used to notify WSService which users are affected.
func (r *roleRepository) GetAffectedUserUUIDs(db *gorm.DB, roleID uint) ([]string, error) {
	var uuids []string
	if err := db.Model(&model.UserRole{}).
		Distinct("user_uuid").
		Where("role_id = ?", roleID).
		Pluck("user_uuid", &uuids).Error; err != nil {
		return nil, err
	}
	return uuids, nil
}

// Delete soft-deletes the role by setting deleted_at + deleted_by, cascading:
//   - DELETE role_permissions WHERE role_id = ?
//   - UPDATE user_roles SET status = suspended WHERE role_id = ?
//   - UPDATE roles SET deleted_at, deleted_by WHERE id = ?
//
// All three operations run inside the caller-supplied *gorm.DB (transaction).
func (r *roleRepository) Delete(db *gorm.DB, role *model.Role) error {
	if err := db.Where("role_id = ?", role.ID).Delete(&model.RolePermission{}).Error; err != nil {
		return err
	}

	if err := db.Model(&model.UserRole{}).
		Where("role_id = ?", role.ID).
		Update("status", model.UserRoleStatusSuspended).Error; err != nil {
		return err
	}

	now := time.Now()
	return db.Model(role).Updates(map[string]interface{}{
		"deleted_at": now,
		"deleted_by": role.DeletedBy,
	}).Error
}
