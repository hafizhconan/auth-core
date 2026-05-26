package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/visea-hive/auth-core/pkg/messages"
)

// InternalAuth returns a Gin middleware that validates requests from internal
// cron/service callers using a pre-shared service key.
//
// The caller must include the key as:
//
//	Authorization: Bearer <INTERNAL_SERVICE_KEY>
func InternalAuth(serviceKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := messages.ParseLang(c.GetHeader("Accept-Language"))

		provided := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if provided == "" || provided != serviceKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": messages.Translate(lang, messages.ErrUnauthorized),
			})
			return
		}

		c.Next()
	}
}
