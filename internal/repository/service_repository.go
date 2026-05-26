package repository

import (
	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/pkg/datatable"
	"gorm.io/gorm"
)

type ServiceRepository interface {
	Create(db *gorm.DB, svc *model.Service) error
	GetAll(db *gorm.DB, dtReq *datatable.Request) ([]model.ServiceDTO, int64, int64, error)
	GetBySlug(db *gorm.DB, slug string) (*model.Service, error)
	GetByID(db *gorm.DB, id uint) (*model.Service, error)
	CreateCredential(db *gorm.DB, cred *model.ServiceCredential) error
	UpdateStatus(db *gorm.DB, id uint, status model.ServiceStatus, updatedBy uint) error
	Update(db *gorm.DB, svc *model.Service) error
}

type serviceRepository struct{}

func NewServiceRepository() ServiceRepository {
	return &serviceRepository{}
}

func (r *serviceRepository) Create(db *gorm.DB, svc *model.Service) error {
	return db.Create(svc).Error
}

func (r *serviceRepository) GetAll(db *gorm.DB, dtReq *datatable.Request) ([]model.ServiceDTO, int64, int64, error) {
	query := db.Model(&model.Service{})

	// 1. Base count without datatable text filters
	var totalData int64
	if err := query.Count(&totalData).Error; err != nil {
		return nil, 0, 0, err
	}

	// 2. Apply Datatable UI Search
	query = dtReq.ApplySearch(query)

	// 3. Count data after all filters are applied
	var totalFiltered int64
	if err := query.Count(&totalFiltered).Error; err != nil {
		return nil, 0, 0, err
	}

	// 4. Apply Datatable Pagination & Sorting before finding
	query = dtReq.ApplyPaginationAndSort(query)

	var svcs []model.Service
	if err := query.Find(&svcs).Error; err != nil {
		return nil, 0, 0, err
	}

	dtos := model.MapToServiceDTOs(svcs)

	return dtos, totalData, totalFiltered, nil
}

func (r *serviceRepository) GetBySlug(db *gorm.DB, slug string) (*model.Service, error) {
	var svc model.Service
	if err := db.Where("slug = ?", slug).First(&svc).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &svc, nil
}

func (r *serviceRepository) GetByID(db *gorm.DB, id uint) (*model.Service, error) {
	var svc model.Service
	if err := db.Preload("Credentials").First(&svc, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &svc, nil
}

func (r *serviceRepository) CreateCredential(db *gorm.DB, cred *model.ServiceCredential) error {
	return db.Create(cred).Error
}

func (r *serviceRepository) UpdateStatus(db *gorm.DB, id uint, status model.ServiceStatus, updatedBy uint) error {
	return db.Model(&model.Service{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_by": updatedBy,
		}).Error
}
  
func (r *serviceRepository) Update(db *gorm.DB, svc *model.Service) error {
	return db.Save(svc).Error
}