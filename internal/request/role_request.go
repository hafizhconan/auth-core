package request

// CreateRoleRequest represents the body for POST /auth/roles.
type CreateRoleRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=255"`
	Description *string `json:"description" binding:"omitempty"`
	OrgID       uint    `json:"org_id" binding:"required,min=1"`
}

// UpdateRoleRequest represents the body for PATCH /auth/roles/:id.
// Both fields are optional — only provided fields will be updated.

type UpdateRoleRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=255"`
	Description *string `json:"description" binding:"omitempty"`
}
