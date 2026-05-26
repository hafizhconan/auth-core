package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/visea-hive/auth-core/internal/request"
	"github.com/visea-hive/auth-core/internal/service"
	"github.com/visea-hive/auth-core/pkg/datatable"
	"github.com/visea-hive/auth-core/pkg/helpers"
	"github.com/visea-hive/auth-core/pkg/messages"
)

type PermissionHandler struct {
	permService service.PermissionService
}

func NewPermissionHandler(permService service.PermissionService) *PermissionHandler {
	return &PermissionHandler{permService: permService}
}

func (h *PermissionHandler) GetAll(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	searchColumns := []string{"key", "full_key"}
	sortColumns := []string{"id", "key", "full_key", "created_at"}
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

	perms, totalData, totalFiltered, err := h.permService.GetAll(dtReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	datatable.Response(c, perms, dtReq.SearchColumns, []string{dtReq.SortColumn}, int(totalData), int(totalFiltered), dtReq.Limit)
}

func (h *PermissionHandler) GetByID(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	perm, err := h.permService.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, messages.ErrPermissionNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrPermissionNotFound)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": perm})
}

func (h *PermissionHandler) CreatePermission(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	svcIDStr := c.Param("svc_id")
	svcID, err := strconv.ParseUint(svcIDStr, 10, 64)
	if err != nil || svcID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	var req request.CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": messages.Translate(lang, messages.ErrGeneralInvalidInput),
			"errors":  validationError.Errors,
		})
		return
	}

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil || userInfo.UserUUID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	perm, err := h.permService.Create(uint(svcID), req, userInfo.UserUUID)
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrServiceNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrServiceNotFound)})
		case errors.Is(err, messages.ErrServiceSuspended):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrServiceSuspended)})
		case errors.Is(err, messages.ErrPermissionKeyExists):
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrPermissionKeyExists)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": messages.Translate(lang, messages.SuccessCreate, "permission"),
		"data":    perm,
	})
}

func (h *PermissionHandler) DeprecatePermission(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	permIDStr := c.Param("id")
	permID, err := strconv.ParseUint(permIDStr, 10, 64)
	if err != nil || permID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil || userInfo.UserUUID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	affectedRolesCount, affectedUsersCount, err := h.permService.GetDeprecateWarning(uint(permID))
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrPermissionNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrPermissionNotFound)})
		case errors.Is(err, messages.ErrPermissionAlreadyDeprecated):
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrPermissionAlreadyDeprecated)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"warning": gin.H{
			"affected_roles": affectedRolesCount,
			"affected_users": affectedUsersCount,
		},
		"confirm": "/auth/permissions/" + permIDStr + "/deprecate/confirm",
	})
}

func (h *PermissionHandler) DeprecatePermissionConfirm(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	permIDStr := c.Param("id")
	permID, err := strconv.ParseUint(permIDStr, 10, 64)
	if err != nil || permID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil || userInfo.UserUUID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	if err = h.permService.Deprecate(uint(permID)); err != nil {
		switch {
		case errors.Is(err, messages.ErrPermissionNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrPermissionNotFound)})
		case errors.Is(err, messages.ErrPermissionAlreadyDeprecated):
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrPermissionAlreadyDeprecated)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": messages.Translate(lang, messages.SuccessUpdate, "permission"),
	})
}