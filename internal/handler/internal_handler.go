package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/visea-hive/auth-core/internal/service"
	"github.com/visea-hive/auth-core/pkg/messages"
)

// InternalHandler handles HTTP requests from internal services / cron jobs.
type InternalHandler struct {
	expiryService service.UserRoleExpiryService
}

// NewInternalHandler creates a new InternalHandler.
func NewInternalHandler(expiryService service.UserRoleExpiryService) *InternalHandler {
	return &InternalHandler{expiryService: expiryService}
}

// ExpireUserRoles handles POST /internal/user-roles/expire
//
// Triggered by the scheduler (or an external Kubernetes CronJob) to find and
// expire all active user_role assignments whose expires_at <= now().
//
// Auth: Authorization: Bearer <INTERNAL_SERVICE_KEY>
//
// Response:
//
//	200 { expired: 0 }           — nothing to expire
//	200 { expired: <count> }     — processed successfully
func (h *InternalHandler) ExpireUserRoles(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	count, err := h.expiryService.ProcessExpiredRoles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": messages.Translate(lang, messages.ErrInternalServer),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"expired": count})
}
