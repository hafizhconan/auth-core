package service

import (
	"crypto/rand"
	"encoding/base64"

	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/internal/repository"
	"github.com/visea-hive/auth-core/internal/request"
	"github.com/visea-hive/auth-core/internal/response"
	"github.com/visea-hive/auth-core/pkg/crypto"
	"github.com/visea-hive/auth-core/pkg/datatable"
	"github.com/visea-hive/auth-core/pkg/messages"
	"gorm.io/gorm"
)

type ServiceService interface {
	Create(req request.CreateServiceRequest, createdBy string) (*response.CreateServiceResponse, error)
	Suspend(id uint, updatedBy string) (*model.Service, error)
	Reactivate(id uint, updatedBy string) (*model.Service, error)
	GetAll(dtReq *datatable.Request) ([]model.ServiceDTO, int64, int64, error)
	GetByID(id uint) (model.ServiceDTO, error)
	Update(id uint, req request.UpdateServiceRequest) (*response.UpdateServiceResponse, error)
}

type serviceService struct {
	db          *gorm.DB
	serviceRepo repository.ServiceRepository
	userRepo    repository.UserRepository
	hasher      *crypto.Hasher
}

func NewServiceService(db *gorm.DB, serviceRepo repository.ServiceRepository, userRepo repository.UserRepository, hasher *crypto.Hasher) ServiceService {
	return &serviceService{
		db:          db,
		serviceRepo: serviceRepo,
		userRepo:    userRepo,
		hasher:      hasher,
	}
}

func (s *serviceService) Create(req request.CreateServiceRequest, createdBy string) (*response.CreateServiceResponse, error) {
	// Get user by UUID to get the ID
	user, err := s.userRepo.GetByUUID(s.db, createdBy)
	if err != nil || user == nil {
		return nil, messages.ErrInternalServer
	}

	// Check if slug already exists
	existing, err := s.serviceRepo.GetBySlug(s.db, req.Slug)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, messages.ErrServiceSlugExists
	}

	// Generate client_id (nanoid style - 16 chars)
	clientID, err := generateNanoID(16)
	if err != nil {
		return nil, err
	}

	// Generate client_secret (32 bytes random)
	clientSecretBytes := make([]byte, 32)
	if _, err := rand.Read(clientSecretBytes); err != nil {
		return nil, err
	}
	clientSecret := base64.RawStdEncoding.EncodeToString(clientSecretBytes)

	// Hash client_secret using argon2id
	clientSecretHash, err := s.hasher.Hash(clientSecret)
	if err != nil {
		return nil, err
	}

	// Create service
	svc := &model.Service{
		CreatedBy:   user.ID,
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		URL:         req.URL,
		Status:      model.ServiceStatusActive,
	}

	if err := s.serviceRepo.Create(s.db, svc); err != nil {
		return nil, err
	}

	// Create credential
	cred := &model.ServiceCredential{
		CreatedBy:        user.ID,
		ServiceID:        svc.ID,
		ClientID:         clientID,
		ClientSecret:     clientSecret,
		ClientSecretHash: clientSecretHash,
	}

	if err := s.serviceRepo.CreateCredential(s.db, cred); err != nil {
		return nil, err
	}

	return &response.CreateServiceResponse{
		Service:      *svc,
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}, nil
}

func (s *serviceService) Update(id uint, req request.UpdateServiceRequest) (*response.UpdateServiceResponse, error) {
	// Get service by ID
	svc, err := s.serviceRepo.GetByID(s.db, id)
	if err != nil {
		return nil, err
	}
	if svc == nil {
		return nil, messages.ErrGeneralNotFound
	}

	// Update fields if provided
	if req.Name != nil {
		svc.Name = *req.Name
	}
	if req.Description != nil {
		svc.Description = req.Description
	}
	if req.URL != nil {
		svc.URL = *req.URL
	}

	// Save updates
	if err := s.serviceRepo.Update(s.db, svc); err != nil {
		return nil, err
	}

	return &response.UpdateServiceResponse{
		Service: *svc,
	}, nil
}

func generateNanoID(size int) (string, error) {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes)[:size], nil
}

func (s *serviceService) Suspend(id uint, updatedBy string) (*model.Service, error) {
	user, err := s.userRepo.GetByUUID(s.db, updatedBy)
	if err != nil || user == nil {
		return nil, messages.ErrInternalServer
	}

	svc, err := s.serviceRepo.GetByID(s.db, id)
	if err != nil {
		return nil, err
	}
	if svc == nil {
		return nil, messages.ErrGeneralNotFound
	}

	if svc.Status == model.ServiceStatusSuspended {
		return nil, messages.ErrServiceSuspended
	}

	if err := s.serviceRepo.UpdateStatus(s.db, id, model.ServiceStatusSuspended, user.ID); err != nil {
		return nil, err
	}

	svc.Status = model.ServiceStatusSuspended
	return svc, nil
}

func (s *serviceService) Reactivate(id uint, updatedBy string) (*model.Service, error) {
	user, err := s.userRepo.GetByUUID(s.db, updatedBy)
	if err != nil || user == nil {
		return nil, messages.ErrInternalServer
	}

	svc, err := s.serviceRepo.GetByID(s.db, id)
	if err != nil {
		return nil, err
	}
	if svc == nil {
		return nil, messages.ErrGeneralNotFound
	}

	if svc.Status == model.ServiceStatusActive {
		return nil, messages.ErrServiceAlreadyActive
	}

	if err := s.serviceRepo.UpdateStatus(s.db, id, model.ServiceStatusActive, user.ID); err != nil {
		return nil, err
	}

	svc.Status = model.ServiceStatusActive
	return svc, nil
}
  
func (s *serviceService) GetAll(dtReq *datatable.Request) ([]model.ServiceDTO, int64, int64, error) {
	return s.serviceRepo.GetAll(s.db, dtReq)
}

func (s *serviceService) GetByID(id uint) (model.ServiceDTO, error) {
	svc, err := s.serviceRepo.GetByID(s.db, id)
	if err != nil {
		return model.ServiceDTO{}, err
	}
	if svc == nil {
		return model.ServiceDTO{}, messages.ErrGeneralNotFound
	}
	return model.MapToServiceDTO(svc), nil
}
