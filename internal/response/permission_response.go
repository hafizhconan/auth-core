package response

import "github.com/visea-hive/auth-core/internal/model"

type CreatePermissionResponse struct {
	Permission model.Permission `json:"permission"`
}