package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/visea-hive/auth-core/internal/request"
	"github.com/visea-hive/auth-core/internal/service"
	"github.com/visea-hive/auth-core/pkg/datatable"
	"github.com/visea-hive/auth-core/pkg/helpers"
	"github.com/visea-hive/auth-core/pkg/messages"
)

const serviceModuleName = "Service"

type ServiceHandler struct {
	serviceService service.ServiceService
}

func NewServiceHandler(serviceService service.ServiceService) *ServiceHandler {
	return &ServiceHandler{serviceService: serviceService}
}

func (h *ServiceHandler) GetAll(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	searchColumns := []string{"name", "slug", "description"}
	sortColumns := []string{"id", "name", "created_at"}
	sortOrders := []string{"asc", "desc"}

	dtReq, err := datatable.ParseRequest(c, searchColumns, sortColumns, sortOrders)
	if err != nil || dtReq == nil {
		switch {
		case errors.Is(err, messages.ErrSortColumn):
			c.JSON(http.StatusBadRequest, gin.H{"error": messages.Translate(lang, messages.ErrSortColumn)})
		case errors.Is(err, messages.ErrSortOrder):
			c.JSON(http.StatusBadRequest, gin.H{"error": messages.Translate(lang, messages.ErrSortOrder)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	svcs, totalData, totalFiltered, err := h.serviceService.GetAll(dtReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	datatable.Response(c, svcs, dtReq.SearchColumns, []string{dtReq.SortColumn}, int(totalData), int(totalFiltered), dtReq.Limit)
}

func (h *ServiceHandler) GetByID(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	id, err := helpers.ParseIDParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrBadRequest), "errors": err.Error()})
		return
	}

	svc, err := h.serviceService.GetByID(id)
	if err != nil {
		if err == messages.ErrGeneralNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": messages.Translate(lang, messages.ErrGeneralNotFound), "details": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": messages.Translate(lang, messages.SuccessGet, serviceModuleName), "data": svc})
}

func (h *ServiceHandler) Create(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	var req request.CreateServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil || userInfo.UserUUID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	resp, err := h.serviceService.Create(req, userInfo.UserUUID)
	if err != nil {
		if errors.Is(err, messages.ErrServiceSlugExists) {
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrServiceSlugExists)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *ServiceHandler) Update(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	id, err := helpers.ParseIDParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrBadRequest), "errors": err.Error()})
		return
	}

	var req request.UpdateServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	resp, err := h.serviceService.Update(id, req)
	if err != nil {
		if errors.Is(err, messages.ErrGeneralNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrGeneralNotFound)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ServiceHandler) Suspend(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	id, err := helpers.ParseIDParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrBadRequest), "errors": err.Error()})
		return
	}

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil || userInfo.UserUUID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	svc, err := h.serviceService.Suspend(uint(id), userInfo.UserUUID)
	if err != nil {
		if errors.Is(err, messages.ErrGeneralNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": messages.Translate(lang, messages.ErrGeneralNotFound)})
			return
		}
		if errors.Is(err, messages.ErrServiceSuspended) {
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrServiceSuspended)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": messages.Translate(lang, messages.SuccessUpdate, "Service"), "data": svc})
}

func (h *ServiceHandler) Reactivate(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	id, err := helpers.ParseIDParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrBadRequest), "errors": err.Error()})
		return
	}

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil || userInfo.UserUUID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	svc, err := h.serviceService.Reactivate(uint(id), userInfo.UserUUID)
	if err != nil {
		if errors.Is(err, messages.ErrGeneralNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": messages.Translate(lang, messages.ErrGeneralNotFound)})
			return
		}
		if errors.Is(err, messages.ErrServiceAlreadyActive) {
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrServiceAlreadyActive)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": messages.Translate(lang, messages.SuccessUpdate, "Service"), "data": svc})
}