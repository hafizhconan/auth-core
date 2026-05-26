package request

type CreatePermissionRequest struct {
	Key         string `json:"key" binding:"required"`
	Description string `json:"description"`
}