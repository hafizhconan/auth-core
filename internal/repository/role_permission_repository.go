package repository

import (
	"github.com/visea-hive/auth-core/internal/model"
	"gorm.io/gorm"
)

// RolePermissionRepository defines the interface for role_permissions table operations.
type RolePermissionRepository interface {
	FindAssignment(db *gorm.DB, roleID, permissionID uint) (*model.RolePermission, error)
	Create(db *gorm.DB, rp *model.RolePermission) error
	Delete(db *gorm.DB, roleID, permissionID uint) error
	GetActiveUserUUIDs(db *gorm.DB, roleID uint) ([]string, error)
	GetAffectedUserIDs(db *gorm.DB, roleID uint) ([]uint, error)
}

type rolePermissionRepository struct {
	db *gorm.DB
}

// NewRolePermissionRepository creates a new instance of RolePermissionRepository.
func NewRolePermissionRepository(db *gorm.DB) RolePermissionRepository {
	return &rolePermissionRepository{db: db}
}

// FindAssignment checks whether a permission is already assigned to a role.
// Returns nil, nil when no row is found.
func (r *rolePermissionRepository) FindAssignment(db *gorm.DB, roleID, permissionID uint) (*model.RolePermission, error) {
	var rp model.RolePermission
	if err := db.Where("role_id = ? AND permission_id = ?", roleID, permissionID).First(&rp).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &rp, nil
}

// Create inserts a new role_permissions row.
func (r *rolePermissionRepository) Create(db *gorm.DB, rp *model.RolePermission) error {
	return db.Create(rp).Error
}

// GetActiveUserUUIDs returns the distinct user_uuid values of all users that
// have an active assignment for the given role.
// Used to notify WSService which users are affected (diagram step 16).
func (r *rolePermissionRepository) GetActiveUserUUIDs(db *gorm.DB, roleID uint) ([]string, error) {
	var uuids []string
	if err := db.Model(&model.UserRole{}).
		Distinct("user_uuid").
		Where("role_id = ? AND status = ?", roleID, model.UserRoleStatusActive).
		Pluck("user_uuid", &uuids).Error; err != nil {
		return nil, err
	}
	return uuids, nil
}

func (r *rolePermissionRepository) Delete(db *gorm.DB, roleID, permissionID uint) error {
	return db.Where("role_id = ? AND permission_id = ?", roleID, permissionID).Delete(&model.RolePermission{}).Error
}

func (r *rolePermissionRepository) GetAffectedUserIDs(db *gorm.DB, roleID uint) ([]uint, error) {
	var userIDs []uint
	if err := db.Model(&model.UserRole{}).
		Distinct("user_id").
		Where("role_id = ? AND status = ?", roleID, model.UserRoleStatusActive).
		Pluck("user_id", &userIDs).Error; err != nil {
		return nil, err
	}
	return userIDs, nil
}
