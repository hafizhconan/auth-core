package model

import "time"

// UserRoleStatus represents the status of a user role assignment.
type UserRoleStatus string

const (
	UserRoleStatusActive    UserRoleStatus = "active"
	UserRoleStatusSuspended UserRoleStatus = "suspended"
	UserRoleStatusExpired   UserRoleStatus = "expired"
)

// ExpiredUserRoleInfo holds the result of the expired-role JOIN query (diagram step 2).
// Combines assignment data with user, role, org, and assigner details for notifications.
type ExpiredUserRoleInfo struct {
	ID        uint
	OrgID     uint
	ExpiresAt *time.Time

	// Target user
	UserUUID        string
	UserEmail       string
	UserDisplayName *string

	// Role info
	RoleName string

	// Organisation info
	OrgName string

	// Assigner (the user who created the assignment, for notification)
	AssignerEmail       string
	AssignerDisplayName *string
}

// UserRole represents a user's role assignment scoped to an organization.
type UserRole struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time      `gorm:"autoCreateTime;not null" json:"created_at"`
	UpdatedAt *time.Time     `gorm:"autoUpdateTime" json:"updated_at,omitempty"`
	CreatedBy uint           `gorm:"not null" json:"created_by"`
	UserUUID  string         `gorm:"type:varchar(36);not null;index" json:"user_uuid"`
	RoleID    uint           `gorm:"not null;index" json:"role_id"`
	OrgID     uint           `gorm:"not null;index" json:"org_id"`
	Status    UserRoleStatus `gorm:"type:varchar(20);not null;default:'active'" json:"status"`
	ExpiresAt *time.Time     `gorm:"" json:"expires_at,omitempty"`

	// Relationships
	User         User         `gorm:"foreignKey:UserUUID;references:UUID" json:"user,omitempty"`
	Role         Role         `gorm:"foreignKey:RoleID;references:ID" json:"role,omitempty"`
	Organization Organization `gorm:"foreignKey:OrgID;references:ID" json:"organization,omitempty"`
}

func (UserRole) TableName() string {
	return "user_roles"
}

// ----- DTOs for List Responses -----

// UserRoleItem represents one row in the "List Roles for User" response.
// Embeds the role summary alongside the assignment metadata.
type UserRoleItem struct {
	AssignmentID uint           `json:"assignment_id"`
	OrgID        uint           `json:"org_id"`
	Status       UserRoleStatus `json:"status"`
	ExpiresAt    *time.Time     `json:"expires_at,omitempty"`
	AssignedAt   time.Time      `json:"assigned_at"`
	Role         RoleItem       `json:"role"`
}

// RoleItem is a compact representation of a role used inside UserRoleItem.
type RoleItem struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	IsSystem    bool    `json:"is_system"`
	OrgID       *uint   `json:"org_id,omitempty"`
}

// RoleUserItem represents one row in the "List Users for Role" response.
// Embeds the user summary alongside the assignment metadata.
type RoleUserItem struct {
	AssignmentID uint           `json:"assignment_id"`
	OrgID        uint           `json:"org_id"`
	Status       UserRoleStatus `json:"status"`
	ExpiresAt    *time.Time     `json:"expires_at,omitempty"`
	AssignedAt   time.Time      `json:"assigned_at"`
	User         UserItem       `json:"user"`
}

// UserItem is a compact representation of a user used inside RoleUserItem.
type UserItem struct {
	UUID        string  `json:"uuid"`
	Email       string  `json:"email"`
	DisplayName *string `json:"display_name,omitempty"`
	Status      string  `json:"status"`
}

// UserRoleDTO represents the API response for a user role assignment.
type UserRoleDTO struct {
	ID        uint           `json:"id"`
	UserUUID  string         `json:"user_uuid"`
	RoleID    uint           `json:"role_id"`
	OrgID     uint           `json:"org_id"`
	Status    UserRoleStatus `json:"status"`
	ExpiresAt *time.Time     `json:"expires_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	CreatedBy uint           `json:"created_by"`
}

// MapToUserRoleDTO maps a UserRole model to its DTO representation.
func MapToUserRoleDTO(ur *UserRole) UserRoleDTO {
	return UserRoleDTO{
		ID:        ur.ID,
		UserUUID:  ur.UserUUID,
		RoleID:    ur.RoleID,
		OrgID:     ur.OrgID,
		Status:    ur.Status,
		ExpiresAt: ur.ExpiresAt,
		CreatedAt: ur.CreatedAt,
		CreatedBy: ur.CreatedBy,
	}
}
