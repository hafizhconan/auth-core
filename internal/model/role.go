package model

import "time"

// Role represents a role that can be assigned to users within an organization.
type Role struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt   time.Time  `gorm:"autoCreateTime;not null" json:"created_at"`
	UpdatedAt   *time.Time `gorm:"autoUpdateTime" json:"updated_at,omitempty"`
	CreatedBy   uint       `gorm:"not null" json:"created_by"`
	UpdatedBy   *uint      `gorm:"" json:"updated_by,omitempty"`
	DeletedAt   *time.Time `gorm:"index" json:"deleted_at,omitempty"`
	DeletedBy   *uint      `gorm:"" json:"deleted_by,omitempty"`
	OrgID       *uint      `gorm:"index" json:"org_id,omitempty"`
	Name        string     `gorm:"type:varchar(255);not null" json:"name"`
	Description *string    `gorm:"type:text" json:"description,omitempty"`
	IsSystem    bool       `gorm:"not null;default:false" json:"is_system"`

	// Relationships
	Organization    *Organization    `gorm:"foreignKey:OrgID;references:ID" json:"organization,omitempty"`
	RolePermissions []RolePermission `gorm:"foreignKey:RoleID;references:ID" json:"role_permissions,omitempty"`
	UserRoles       []UserRole       `gorm:"foreignKey:RoleID;references:ID" json:"user_roles,omitempty"`
}

func (Role) TableName() string {
	return "roles"
}

// RoleDTO represents the API response for a role.
type RoleDTO struct {
	ID          uint       `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	OrgID       *uint      `json:"org_id,omitempty"`
	IsSystem    bool       `json:"is_system"`
	CreatedBy   uint       `json:"created_by"`
	UpdatedBy   *uint      `json:"updated_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}

// MapToRoleDTO maps a Role model to its DTO representation.
func MapToRoleDTO(r *Role) RoleDTO {
	return RoleDTO{
		ID:          r.ID,
		Name:        r.Name,
		Description: r.Description,
		OrgID:       r.OrgID,
		IsSystem:    r.IsSystem,
		CreatedBy:   r.CreatedBy,
		UpdatedBy:   r.UpdatedBy,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}
