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

// RoleHandler handles HTTP requests for role management.
type RoleHandler struct {
	roleService service.RoleService
}

// NewRoleHandler creates a new RoleHandler.
func NewRoleHandler(roleService service.RoleService) *RoleHandler {
	return &RoleHandler{roleService: roleService}
}

func (h *RoleHandler) GetAll(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	searchColumns := []string{"name", "slug"}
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

	roles, totalData, totalFiltered, err := h.roleService.GetAll(dtReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	datatable.Response(c, roles, dtReq.SearchColumns, []string{dtReq.SortColumn}, int(totalData), int(totalFiltered), dtReq.Limit)
}

func (h *RoleHandler) GetByID(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	idStr := c.Param("id")
	roleID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || roleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	dto, err := h.roleService.GetByID(uint(roleID))
	if err != nil {
		if errors.Is(err, messages.ErrRoleNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrRoleNotFound)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": dto})
}

// DeleteRole handles DELETE /auth/roles/:id
func (h *RoleHandler) DeleteRole(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	idStr := c.Param("id")
	roleID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || roleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	if err := h.roleService.DeleteRole(c.Request.Context(), userInfo.UserUUID, uint(roleID)); err != nil {
		var activeErr *service.ErrActiveAssignments
		if errors.As(err, &activeErr) {
			c.JSON(http.StatusConflict, gin.H{
				"message": messages.Translate(lang, messages.ErrGeneralInvalidInput),
				"error":   activeErr.Error(),
				"count":   activeErr.Count,
			})
			return
		}
		switch {
		case errors.Is(err, messages.ErrRoleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrRoleNotFound)})
		case errors.Is(err, messages.ErrRoleIsSystem):
			c.JSON(http.StatusForbidden, gin.H{"message": messages.Translate(lang, messages.ErrRoleIsSystem)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.Status(http.StatusNoContent)
}

// UpdateRole handles PATCH /auth/roles/:id
func (h *RoleHandler) UpdateRole(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	idStr := c.Param("id")
	roleID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || roleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	var req request.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": messages.Translate(lang, messages.ErrGeneralInvalidInput),
			"errors":  validationError.Errors,
		})
		return
	}

	dto, err := h.roleService.UpdateRole(c.Request.Context(), userInfo.UserUUID, uint(roleID), req)
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrRoleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrRoleNotFound)})
		case errors.Is(err, messages.ErrRoleIsSystem):
			c.JSON(http.StatusForbidden, gin.H{"message": messages.Translate(lang, messages.ErrRoleIsSystem)})
		case errors.Is(err, messages.ErrRoleNameTaken):
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrRoleNameTaken)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": messages.Translate(lang, messages.SuccessUpdate, "role"),
		"data":    dto,
	})
}

// CreateRole handles POST /auth/roles
//
// Creates a new role scoped to an organisation.
// Requires a valid JWT (Auth middleware) and the "auth:roles:write" permission.
//
// Response: 201 { role } on success.
func (h *RoleHandler) CreateRole(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	// --- Bind & validate request body ---
	var req request.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": messages.Translate(lang, messages.ErrGeneralInvalidInput),
			"errors":  validationError.Errors,
		})
		return
	}

	// --- Get actor from JWT context ---
	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	// --- Delegate to service ---
	dto, err := h.roleService.CreateRole(c.Request.Context(), userInfo.UserUUID, req)
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrOrganizationNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrOrganizationNotFound)})
		case errors.Is(err, messages.ErrRoleNameTaken):
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrRoleNameTaken)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	// --- 201 Created ---
	c.JSON(http.StatusCreated, gin.H{
		"message": messages.Translate(lang, messages.SuccessCreate, "role"),
		"data":    dto,
	})
}