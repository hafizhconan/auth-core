package model

import "time"

// ServiceCredential holds client credentials for a service.
type ServiceCredential struct {
	ID               uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt        time.Time  `gorm:"autoCreateTime;not null" json:"created_at"`
	CreatedBy        uint       `gorm:"not null" json:"created_by"`
	ServiceID        uint       `gorm:"not null;index" json:"service_id"`
	ClientID         string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"client_id"`
	ClientSecret     string     `gorm:"type:varchar(255);not null" json:"-"` // never exposed
	ClientSecretHash string     `gorm:"type:varchar(255);not null" json:"client_secret_hash"`
	RevokedAt        *time.Time `gorm:"" json:"revoked_at,omitempty"`

	// Relationships
	Service Service `gorm:"foreignKey:ServiceID;references:ID" json:"service,omitempty"`
}

func (ServiceCredential) TableName() string {
	return "service_credentials"
}
