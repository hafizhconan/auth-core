package response

import "github.com/visea-hive/auth-core/internal/model"

// CreateServiceResponse represents the response for creating a service.
type CreateServiceResponse struct {
	Service      model.Service `json:"service"`
	ClientID     string        `json:"client_id"`
	ClientSecret string        `json:"client_secret"`
}

// UpdateServiceResponse represents the response for updating a service.
type UpdateServiceResponse struct {
	Service model.Service `json:"service"`
}