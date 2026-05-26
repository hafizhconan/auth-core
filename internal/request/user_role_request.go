package request

// AssignRoleRequest represents the body for POST /auth/users/:user_id/roles.
type AssignRoleRequest struct {
	RoleID    uint    `json:"role_id" binding:"required,min=1"`
	OrgID     uint    `json:"org_id" binding:"required,min=1"`
	ExpiresAt *string `json:"expires_at" binding:"omitempty"`
}
