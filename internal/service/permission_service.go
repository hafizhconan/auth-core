package service

import (
	"time"

	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/internal/repository"
	"github.com/visea-hive/auth-core/internal/request"
	"github.com/visea-hive/auth-core/pkg/datatable"
	"github.com/visea-hive/auth-core/pkg/messages"
	"gorm.io/gorm"
)

type PermissionService interface {
	GetAll(dtReq *datatable.Request) ([]model.Permission, int64, int64, error)
	GetByID(id uint) (model.Permission, error)
	Create(svcID uint, req request.CreatePermissionRequest, userUUID string) (*model.Permission, error)
	GetDeprecateWarning(permID uint) (int64, int64, error)
	Deprecate(permID uint) error
}

type permissionService struct {
	db          *gorm.DB
	permRepo    repository.PermissionRepository
	serviceRepo repository.ServiceRepository
	userRepo    repository.UserRepository
}

func NewPermissionService(
	db *gorm.DB,
	permRepo repository.PermissionRepository,
	serviceRepo repository.ServiceRepository,
	userRepo repository.UserRepository,
) PermissionService {
	return &permissionService{
		db:          db,
		permRepo:    permRepo,
		serviceRepo: serviceRepo,
		userRepo:    userRepo,
	}
}

func (s *permissionService) GetAll(dtReq *datatable.Request) ([]model.Permission, int64, int64, error) {
	return s.permRepo.GetAll(s.db, dtReq)
}

func (s *permissionService) GetByID(id uint) (model.Permission, error) {
	perm, err := s.permRepo.GetByID(s.db, id)
	if err != nil {
		return model.Permission{}, err
	}
	if perm == nil {
		return model.Permission{}, messages.ErrPermissionNotFound
	}
	return *perm, nil
}

func (s *permissionService) Create(svcID uint, req request.CreatePermissionRequest, userUUID string) (*model.Permission, error) {
	user, err := s.userRepo.GetByUUID(s.db, userUUID)
	if err != nil || user == nil {
		return nil, messages.ErrInternalServer
	}

	svc, err := s.serviceRepo.GetByID(s.db, svcID)
	if err != nil {
		return nil, err
	}
	if svc == nil {
		return nil, messages.ErrServiceNotFound
	}
	if svc.Status != model.ServiceStatusActive {
		return nil, messages.ErrServiceSuspended
	}

	fullKey := svc.Slug + ":" + req.Key
	existing, err := s.permRepo.GetByFullKey(s.db, fullKey)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, messages.ErrPermissionKeyExists
	}

	perm := &model.Permission{
		CreatedBy: user.ID,
		SvcID:     svcID,
		Key:       req.Key,
		FullKey:   fullKey,
	}
	if req.Description != "" {
		perm.Description = &req.Description
	}

	if err := s.permRepo.Create(s.db, perm); err != nil {
		return nil, err
	}
	return perm, nil
}

func (s *permissionService) GetDeprecateWarning(permID uint) (int64, int64, error) {
	perm, err := s.permRepo.GetByID(s.db, permID)
	if err != nil {
		return 0, 0, err
	}
	if perm == nil {
		return 0, 0, messages.ErrPermissionNotFound
	}
	if perm.IsDeprecated {
		return 0, 0, messages.ErrPermissionAlreadyDeprecated
	}

	affectedRolesCount, err := s.permRepo.CountAffectedRoles(s.db, permID)
	if err != nil {
		return 0, 0, err
	}
	affectedUsersCount, err := s.permRepo.CountAffectedUsers(s.db, permID)
	if err != nil {
		return 0, 0, err
	}
	return affectedRolesCount, affectedUsersCount, nil
}

func (s *permissionService) Deprecate(permID uint) error {
	perm, err := s.permRepo.GetByID(s.db, permID)
	if err != nil {
		return err
	}
	if perm == nil {
		return messages.ErrPermissionNotFound
	}
	if perm.IsDeprecated {
		return messages.ErrPermissionAlreadyDeprecated
	}

	now := time.Now()
	perm.IsDeprecated = true
	perm.DeprecatedAt = &now

	return s.permRepo.Deprecate(s.db, perm)
}