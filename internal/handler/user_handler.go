package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/visea-hive/auth-core/internal/request"
	"github.com/visea-hive/auth-core/internal/service"
	"github.com/visea-hive/auth-core/pkg/helpers"
	"github.com/visea-hive/auth-core/pkg/messages"
)

// UserHandler handles HTTP requests for user-level operations.
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// AssignRole handles POST /auth/users/:user_id/roles
//
// Assigns a role to the target user within an organisation.
// Requires a valid JWT (Auth middleware) and the "auth:users:write" permission.
//
// Response: 201 { user_role } on success.
func (h *UserHandler) AssignRole(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	// --- Path param :user_id (UUID) ---
	targetUserUUID := c.Param("user_id")
	if targetUserUUID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	// --- Bind & validate request body ---
	var req request.AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": messages.Translate(lang, messages.ErrGeneralInvalidInput),
			"errors":  validationError.Errors,
		})
		return
	}

	// --- Actor from JWT ---
	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	// --- Delegate to service ---
	dto, err := h.userService.AssignRole(c.Request.Context(), userInfo.UserUUID, targetUserUUID, req)
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrUserNotFound)})
		case errors.Is(err, messages.ErrRoleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrRoleNotFound)})
		case errors.Is(err, messages.ErrRoleOrgMismatch):
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrRoleOrgMismatch)})
		case errors.Is(err, messages.ErrUserRoleAlreadyAssigned):
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrUserRoleAlreadyAssigned)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	// --- 201 Created ---
	c.JSON(http.StatusCreated, gin.H{
		"message": messages.Translate(lang, messages.SuccessCreate, "user role"),
		"data":    dto,
	})
}

// RevokeRole handles DELETE /auth/users/:user_id/roles/:role_id?org_id=:org_id
//
// Revokes (soft-deletes) an active role assignment by setting status to 'suspended'.
// Requires a valid JWT (Auth middleware) and the "auth:users:write" permission.
//
// Response: 204 No Content on success.
func (h *UserHandler) RevokeRole(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	// --- Path param :user_id ---
	targetUserUUID := c.Param("user_id")
	if targetUserUUID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	// --- Path param :role_id ---
	roleIDStr := c.Param("role_id")
	roleID, err := strconv.ParseUint(roleIDStr, 10, 64)
	if err != nil || roleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput)})
		return
	}

	// --- Query param ?org_id ---
	orgIDStr := c.Query("org_id")
	orgID, err := strconv.ParseUint(orgIDStr, 10, 64)
	if err != nil || orgID == 0 {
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
	if err := h.userService.RevokeRole(
		c.Request.Context(),
		userInfo.UserUUID,
		targetUserUUID,
		uint(roleID),
		uint(orgID),
	); err != nil {
		switch {
		case errors.Is(err, messages.ErrUserRoleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrUserRoleNotFound)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	// --- 204 No Content ---
	c.Status(http.StatusNoContent)
}
