package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/visea-hive/auth-core/internal/service"
	"github.com/visea-hive/auth-core/pkg/messages"
)

// UserRoleHandler handles HTTP requests for user-role query operations.
type UserRoleHandler struct {
	userRoleService service.UserRoleService
}

// NewUserRoleHandler creates a new UserRoleHandler.
func NewUserRoleHandler(userRoleService service.UserRoleService) *UserRoleHandler {
	return &UserRoleHandler{userRoleService: userRoleService}
}

// ListRolesForUser handles GET /auth/users/:user_id/roles
//
// Returns the list of role assignments for the target user.
// Optional query params: org_id, status.
// Requires a valid JWT (Auth middleware) and the "auth:users:read" permission.
//
// Response: 200 { data: []UserRoleItem }
func (h *UserRoleHandler) ListRolesForUser(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	targetUserUUID := c.Param("user_id")
	if targetUserUUID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	// --- Optional filters ---
	var orgID *uint
	if v := c.Query("org_id"); v != "" {
		id, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
			return
		}
		parsed := uint(id)
		orgID = &parsed
	}

	var status *string
	if v := c.Query("status"); v != "" {
		status = &v
	}

	// --- Delegate to service ---
	items, err := h.userRoleService.ListRolesForUser(c.Request.Context(), targetUserUUID, orgID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items})
}

// ListUsersForRole handles GET /auth/roles/:role_id/users
//
// Returns the list of user assignments for the target role.
// Optional query params: org_id, status.
// Requires a valid JWT (Auth middleware) and the "auth:users:read" permission.
//
// Response: 200 { data: []RoleUserItem }
func (h *UserRoleHandler) ListUsersForRole(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	roleIDStr := c.Param("role_id")
	roleID, err := strconv.ParseUint(roleIDStr, 10, 64)
	if err != nil || roleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	// --- Optional filters ---
	var orgID *uint
	if v := c.Query("org_id"); v != "" {
		id, parseErr := strconv.ParseUint(v, 10, 64)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
			return
		}
		parsed := uint(id)
		orgID = &parsed
	}

	var status *string
	if v := c.Query("status"); v != "" {
		status = &v
	}

	// --- Delegate to service ---
	items, err := h.userRoleService.ListUsersForRole(c.Request.Context(), uint(roleID), orgID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items})
}
