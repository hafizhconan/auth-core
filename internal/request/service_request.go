package request

// CreateServiceRequest represents the payload for creating a service.
type CreateServiceRequest struct {
	Name        string  `json:"name" binding:"required"`
	Slug        string  `json:"slug" binding:"required"`
	Description *string `json:"description"`
	URL         string  `json:"url" binding:"required"`
}

// UpdateServiceRequest represents the payload for updating a service.
type UpdateServiceRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	URL         *string `json:"url"`
}