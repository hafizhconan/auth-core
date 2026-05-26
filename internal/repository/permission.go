package repository

import (
	"context"

	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/pkg/datatable"
	"gorm.io/gorm"
)

type PermissionRepository interface {
	LoadPermissionsFromDB(ctx context.Context, roleID uint) []string
	GetAll(db *gorm.DB, dtReq *datatable.Request) ([]model.Permission, int64, int64, error)
	GetByID(db *gorm.DB, id uint) (*model.Permission, error)
	GetByFullKey(db *gorm.DB, fullKey string) (*model.Permission, error)
	Create(db *gorm.DB, perm *model.Permission) error
	CountAffectedRoles(db *gorm.DB, permissionID uint) (int64, error)
	CountAffectedUsers(db *gorm.DB, permissionID uint) (int64, error)
	Deprecate(db *gorm.DB, perm *model.Permission) error
}

type permissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) LoadPermissionsFromDB(ctx context.Context, roleID uint) []string {
	var fullKeys []string
	r.db.WithContext(ctx).
		Table("role_permissions").
		Select("permissions.full_key").
		Joins("JOIN permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ?", roleID).
		Where("permissions.is_deprecated = false").
		Pluck("full_key", &fullKeys)

	return fullKeys
}

func (r *permissionRepository) GetAll(db *gorm.DB, dtReq *datatable.Request) ([]model.Permission, int64, int64, error) {
	query := db.Model(&model.Permission{})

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

	var perms []model.Permission
	if err := query.Find(&perms).Error; err != nil {
		return nil, 0, 0, err
	}

	return perms, totalData, totalFiltered, nil
}

func (r *permissionRepository) GetByID(db *gorm.DB, id uint) (*model.Permission, error) {
	var perm model.Permission
	if err := db.First(&perm, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &perm, nil
}

func (r *permissionRepository) GetByFullKey(db *gorm.DB, fullKey string) (*model.Permission, error) {
	var perm model.Permission
	if err := db.Where("full_key = ?", fullKey).First(&perm).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &perm, nil
}

func (r *permissionRepository) Create(db *gorm.DB, perm *model.Permission) error {
	return db.Create(perm).Error
}

func (r *permissionRepository) CountAffectedRoles(db *gorm.DB, permissionID uint) (int64, error) {
	var count int64
	if err := db.Model(&model.RolePermission{}).
		Where("permission_id = ?", permissionID).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *permissionRepository) CountAffectedUsers(db *gorm.DB, permissionID uint) (int64, error) {
	var count int64
	if err := db.Model(&model.UserRole{}).
		Distinct("user_uuid").
		Joins("JOIN role_permissions ON user_roles.role_id = role_permissions.role_id").
		Where("role_permissions.permission_id = ?", permissionID).
		Where("user_roles.status = ?", model.UserRoleStatusActive).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *permissionRepository) Deprecate(db *gorm.DB, perm *model.Permission) error {
	return db.Save(perm).Error
}
