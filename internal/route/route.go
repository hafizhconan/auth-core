package route

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/visea-hive/auth-core/internal/config"
	"github.com/visea-hive/auth-core/internal/handler"
	"github.com/visea-hive/auth-core/internal/middleware"
	"github.com/visea-hive/auth-core/internal/repository"
	"github.com/visea-hive/auth-core/internal/scheduler"
	"github.com/visea-hive/auth-core/internal/service"
	"github.com/visea-hive/auth-core/pkg/crypto"
	"github.com/visea-hive/auth-core/pkg/jwt"
	"github.com/visea-hive/auth-core/pkg/logger"
	"gorm.io/gorm"
)

func InitRoutes(router *gin.Engine, appConfig *config.AppConfig, rdb *redis.Client, db *gorm.DB, jwtManager *jwt.Manager, hasher *crypto.Hasher, log *logger.Logger) *scheduler.Scheduler {
	// Initialize Dependencies
	orgRepo := repository.NewOrganizationRepository(db)
	orgService := service.NewOrganizationService(orgRepo, db)
	orgHandler := handler.NewOrganizationHandler(orgService)

	userRepo := repository.NewUserRepository(db)
	authRepo := repository.NewAuthRepository(db)
	authService := service.NewAuthService(db, rdb, userRepo, authRepo, *jwtManager, *hasher, log, appConfig.Name, appConfig.URL)
	authHandler := handler.NewAuthHandler(authService)

	roleRepo := repository.NewRoleRepository(db)

	roleService := service.NewRoleService(db, userRepo, orgRepo, roleRepo)
	roleHandler := handler.NewRoleHandler(roleService)
	permRepo := repository.NewPermissionRepository(db)
	rolePermRepo := repository.NewRolePermissionRepository(db)
	rolePermService := service.NewRolePermissionService(db, userRepo, roleRepo, permRepo, rolePermRepo)
	rolePermHandler := handler.NewRolePermissionHandler(rolePermService)
	serviceRepo := repository.NewServiceRepository()
	serviceService := service.NewServiceService(db, serviceRepo, userRepo, hasher)
	serviceHandler := handler.NewServiceHandler(serviceService)
	permService := service.NewPermissionService(db, permRepo, serviceRepo, userRepo)
	permHandler := handler.NewPermissionHandler(permService)

	userRoleRepo := repository.NewUserRoleRepository(db)
	userRoleService := service.NewUserRoleService(db, userRoleRepo)
	userRoleHandler := handler.NewUserRoleHandler(userRoleService)
	userService := service.NewUserService(db, userRepo, roleRepo, userRoleRepo)
	userHandler := handler.NewUserHandler(userService)

	// Expiry service + internal handler
	expiryService := service.NewUserRoleExpiryService(db, userRoleRepo)
	internalHandler := handler.NewInternalHandler(expiryService)
	sched := scheduler.New(expiryService)

	api := router.Group("/api/v1")
	{
		api.GET("/health", handler.HealthCheck)

		// Auth Routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.GET("/verify-email", authHandler.VerifyEmail)
			auth.POST("/password/forgot", authHandler.ForgotPassword)
			auth.POST("/password/reset", authHandler.ResetPassword)
			auth.POST("/login", authHandler.Login)
			auth.POST("/mfa/verify", authHandler.VerifyMFA)
			auth.POST("/otp/request", authHandler.RequestOTP)
			auth.POST("/otp/verify", authHandler.VerifyOTP)
			auth.POST("/invite", authHandler.InviteUser)
			auth.GET("/accept-invite", authHandler.GetInviteDetails)
			auth.POST("/accept-invite/complete", authHandler.RegisterInvited)
			auth.POST("/token/refresh", authHandler.Refresh)

			// Authenticated Profile Routes
			meGroup := auth.Group("/me")
			meGroup.Use(middleware.Auth(jwtManager, rdb))
			{
				meGroup.GET("", authHandler.GetProfile)
				meGroup.PUT("", authHandler.UpdateProfile)
			}

			// Service Routes (protected)
			svcGroup := auth.Group("/services")
			svcGroup.Use(middleware.Auth(jwtManager, rdb))
			svcGroup.GET("", middleware.Permission("auth:services:read", db, rdb), serviceHandler.GetAll)
			svcGroup.GET("/:id", middleware.Permission("auth:services:read", db, rdb), serviceHandler.GetByID)
			svcGroup.POST("", middleware.Permission("auth:services:write", db, rdb), serviceHandler.Create)
			svcGroup.PATCH("/:id/suspend", middleware.Permission("auth:services:write", db, rdb), serviceHandler.Suspend)
			svcGroup.PATCH("/:id/reactivate", middleware.Permission("auth:services:write", db, rdb), serviceHandler.Reactivate)
			svcGroup.PATCH("/:id", middleware.Permission("auth:services:write", db, rdb), serviceHandler.Update)
			svcGroup.POST("/:svc_id/permissions", middleware.Permission("auth:roles:write", db, rdb), permHandler.CreatePermission)

			// Permission Routes
			permGroup := auth.Group("/permissions")
			permGroup.Use(middleware.Auth(jwtManager, rdb))
			{
				permGroup.GET("", permHandler.GetAll)
				permGroup.GET("/:id", permHandler.GetByID)
				permGroup.PATCH("/:id/deprecate",
					middleware.Permission("auth:roles:write", db, rdb),
					permHandler.DeprecatePermission,
				)
				permGroup.PATCH("/:id/deprecate/confirm",
					middleware.Permission("auth:roles:write", db, rdb),
					permHandler.DeprecatePermissionConfirm,
				)
			}
		}

		// Role Routes (authenticated)
		rolesGroup := api.Group("/auth/roles")
		rolesGroup.Use(middleware.Auth(jwtManager, rdb))
		{
			rolesGroup.GET("", middleware.Permission("auth:roles:read", db, rdb), roleHandler.GetAll)
			rolesGroup.GET("/:role_id", middleware.Permission("auth:roles:read", db, rdb), roleHandler.GetByID)
			rolesGroup.POST("",
				middleware.Permission("auth:roles:write", db, rdb),
				roleHandler.CreateRole,
			)
			rolesGroup.PATCH("/:role_id",
				middleware.Permission("auth:roles:write", db, rdb),
				roleHandler.UpdateRole,
			)
			rolesGroup.DELETE("/:role_id",
				middleware.Permission("auth:roles:write", db, rdb),
				roleHandler.DeleteRole,
			)
			rolesGroup.POST("/:role_id/permissions/:permission_id",
				middleware.Permission("auth:roles:write", db, rdb),
				rolePermHandler.AssignPermission,
			)
			rolesGroup.DELETE("/:role_id/permissions/:permission_id",
				middleware.Permission("auth:roles:write", db, rdb),
				rolePermHandler.UnassignPermission,
			)
			rolesGroup.GET("/:role_id/users",
				middleware.Permission("auth:users:read", db, rdb),
				userRoleHandler.ListUsersForRole,
			)
		}

		usersGroup := api.Group("/auth/users")
		usersGroup.Use(middleware.Auth(jwtManager, rdb))
		{
			usersGroup.POST("/:user_id/roles",
				middleware.Permission("auth:users:write", db, rdb),
				userHandler.AssignRole,
			)
			usersGroup.DELETE("/:user_id/roles/:role_id",
				middleware.Permission("auth:users:write", db, rdb),
				userHandler.RevokeRole,
			)
			usersGroup.GET("/:user_id/roles",
				middleware.Permission("auth:users:read", db, rdb),
				userRoleHandler.ListRolesForUser,
			)
		}

		// Organization Routes
		orgGroup := api.Group("/organizations")

		// Apply authentication middleware to all org routes
		orgGroup.Use(middleware.Auth(jwtManager, rdb))
		{
			// Bulk operations (Must come before /:id routes to avoid conflict)
			orgGroup.DELETE("/bulk", middleware.Permission("auth:organization:delete", db, rdb), orgHandler.BulkDelete)
			orgGroup.PUT("/bulk/restore", middleware.Permission("auth:organization:restore", db, rdb), orgHandler.BulkRestore)

			// Deleted entities fetching
			orgGroup.GET("/deleted", middleware.Permission("auth:organization:read", db, rdb), orgHandler.GetAllDeleted)
			orgGroup.GET("/deleted/:id", middleware.Permission("auth:organization:read", db, rdb), orgHandler.GetDeletedByID)

			// Example: Require specific permissions for creating and deleting
			orgGroup.POST("", middleware.Permission("auth:organization:create", db, rdb), orgHandler.Create)
			orgGroup.DELETE("/:id", middleware.Permission("auth:organization:delete", db, rdb), orgHandler.Delete)

			// General authenticated endpoints
			orgGroup.GET("", middleware.Permission("auth:organization:read", db, rdb), orgHandler.GetAll)
			orgGroup.GET("/:id", middleware.Permission("auth:organization:read", db, rdb), orgHandler.GetByID)
			orgGroup.PUT("/:id", middleware.Permission("auth:organization:update", db, rdb), orgHandler.Update)
			orgGroup.PUT("/:id/restore", middleware.Permission("auth:organization:restore", db, rdb), orgHandler.Restore)
		}
	}

	// Internal Routes (cron / service-to-service, no JWT)
	internal := router.Group("/internal")
	internal.Use(middleware.InternalAuth(appConfig.InternalKey))
	{
		internal.POST("/user-roles/expire", internalHandler.ExpireUserRoles)
	}

	return sched
}
