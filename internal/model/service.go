package model

import "time"

// ServiceStatus represents the status of a service.
type ServiceStatus string

const (
	ServiceStatusActive    ServiceStatus = "active"
	ServiceStatusInactive  ServiceStatus = "inactive"
	ServiceStatusSuspended ServiceStatus = "suspended"
)

// Service represents a registered microservice or application.
type Service struct {
	ID          uint          `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt   time.Time     `gorm:"autoCreateTime;not null" json:"created_at"`
	CreatedBy   uint          `gorm:"not null" json:"created_by"`
	UpdatedAt   time.Time     `gorm:"autoUpdateTime" json:"updated_at"`
	UpdatedBy   uint          `json:"updated_by"`
	Name        string        `gorm:"type:varchar(255);uniqueIndex;not null" json:"name"`
	Slug        string        `gorm:"type:varchar(255);uniqueIndex;not null" json:"slug"`
	Description *string       `gorm:"type:text" json:"description,omitempty"`
	URL         string        `gorm:"type:varchar(255);not null" json:"url"`
	Status      ServiceStatus `gorm:"type:varchar(20);not null;default:'active'" json:"status"`

	// Relationships
	Permissions []Permission        `gorm:"foreignKey:SvcID;references:ID" json:"permissions,omitempty"`
	Credentials []ServiceCredential `gorm:"foreignKey:ServiceID;references:ID" json:"credentials,omitempty"`
}

func (Service) TableName() string {
	return "services"
}

// ServiceDTO represents the API response for a service.
type ServiceDTO struct {
	ID          uint       `json:"id"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description *string  `json:"description"`
	URL         string    `json:"url"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func MapToServiceDTO(svc *Service) ServiceDTO {
	if svc == nil {
		return ServiceDTO{}
	}

	return ServiceDTO{
		ID:          svc.ID,
		Name:        svc.Name,
		Slug:        svc.Slug,
		Description: svc.Description,
		URL:         svc.URL,
		Status:      string(svc.Status),
		CreatedAt:   svc.CreatedAt,
	}
}

func MapToServiceDTOs(svcs []Service) []ServiceDTO {
	var dtos []ServiceDTO
	for _, svc := range svcs {
		dtos = append(dtos, MapToServiceDTO(&svc))
	}
	return dtos
}
