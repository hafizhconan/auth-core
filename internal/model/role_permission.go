package model

import "time"

// RolePermission represents a many-to-many link between roles and permissions.
type RolePermission struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt    time.Time `gorm:"autoCreateTime;not null" json:"created_at"`
	CreatedBy    uint      `gorm:"not null" json:"created_by"`
	RoleID       uint      `gorm:"not null;index" json:"role_id"`
	PermissionID uint      `gorm:"not null;index" json:"permission_id"`

	// Relationships
	Role       Role       `gorm:"foreignKey:RoleID;references:ID" json:"role,omitempty"`
	Permission Permission `gorm:"foreignKey:PermissionID;references:ID" json:"permission,omitempty"`
}

func (RolePermission) TableName() string {
	return "role_permissions"
}

// RolePermissionDTO represents the API response for a role-permission assignment.
type RolePermissionDTO struct {
	ID           uint      `json:"id"`
	RoleID       uint      `json:"role_id"`
	PermissionID uint      `json:"permission_id"`
	CreatedBy    uint      `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}

// MapToRolePermissionDTO maps a RolePermission model to its DTO representation.
func MapToRolePermissionDTO(rp *RolePermission) RolePermissionDTO {
	return RolePermissionDTO{
		ID:           rp.ID,
		RoleID:       rp.RoleID,
		PermissionID: rp.PermissionID,
		CreatedBy:    rp.CreatedBy,
		CreatedAt:    rp.CreatedAt,
	}
}
