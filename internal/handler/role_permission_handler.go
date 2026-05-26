package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/visea-hive/auth-core/internal/service"
	"github.com/visea-hive/auth-core/pkg/helpers"
	"github.com/visea-hive/auth-core/pkg/messages"
)

// RolePermissionHandler handles HTTP requests for role-permission assignments.
type RolePermissionHandler struct {
	rolePermService service.RolePermissionService
}

// NewRolePermissionHandler creates a new RolePermissionHandler.
func NewRolePermissionHandler(rolePermService service.RolePermissionService) *RolePermissionHandler {
	return &RolePermissionHandler{rolePermService: rolePermService}
}

// AssignPermission handles POST /auth/roles/:role_id/permissions/:permission_id
//
// Assigns a permission to an existing, non-system role.
// Requires a valid JWT (Auth middleware) and the "auth:roles:write" permission.
//
// Response: 201 { role_permission } on success.
func (h *RolePermissionHandler) AssignPermission(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	// --- Path param :role_id ---
	roleIDStr := c.Param("role_id")
	roleID, err := strconv.ParseUint(roleIDStr, 10, 64)
	if err != nil || roleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	// --- Path param :permission_id ---
	permIDStr := c.Param("permission_id")
	permID, err := strconv.ParseUint(permIDStr, 10, 64)
	if err != nil || permID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	// --- Actor from JWT ---
	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	// --- Delegate to service ---
	dto, err := h.rolePermService.AssignPermission(c.Request.Context(), userInfo.UserUUID, uint(roleID), uint(permID))
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrRoleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrRoleNotFound)})
		case errors.Is(err, messages.ErrPermissionNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrPermissionNotFound)})
		case errors.Is(err, messages.ErrPermissionDeprecated):
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrPermissionDeprecated)})
		case errors.Is(err, messages.ErrPermissionAlreadyAssigned):
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrPermissionAlreadyAssigned)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	// --- 201 Created ---
	c.JSON(http.StatusCreated, gin.H{
		"message": messages.Translate(lang, messages.SuccessCreate, "role permission"),
		"data":    dto,
	})
}

func (h *RolePermissionHandler) UnassignPermission(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	roleIDStr := c.Param("id")
	roleID, err := strconv.ParseUint(roleIDStr, 10, 64)
	if err != nil || roleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	permIDStr := c.Param("permission_id")
	permID, err := strconv.ParseUint(permIDStr, 10, 64)
	if err != nil || permID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	_, err = h.rolePermService.UnassignPermission(c.Request.Context(), userInfo.UserUUID, uint(roleID), uint(permID))
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrRoleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrRoleNotFound)})
		case errors.Is(err, messages.ErrPermissionNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrPermissionNotFound)})
		case errors.Is(err, messages.ErrRolePermissionNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrRolePermissionNotFound)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.Status(http.StatusNoContent)
}
