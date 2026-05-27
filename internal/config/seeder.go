package config

import (
	"log/slog"
	"time"

	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/pkg/crypto"
	"gorm.io/gorm"
)

// RunSeeder sets up initial data needed by auth-core to function.
func RunSeeder(db *gorm.DB, hasher *crypto.Hasher) {
	slog.Info("Running seeder...")

	// 1. Create Organization (Al Ahzar School)
	org := model.Organization{
		Name:        "Al Ahzar School",
		Slug:        "al-ahzar-school",
		Description: ptr("Main Organization for Al Ahzar School System"),
		Level:       1,
		Status:      model.StatusActive,
	}
	if err := db.Where("slug = ?", org.Slug).FirstOrCreate(&org).Error; err != nil {
		slog.Error("Failed to seed organization", "error", err)
		return
	}

	// 2. Create Service (Auth Core)
	svcAuth := model.Service{
		Name:        "Auth Core",
		Slug:        "auth",
		Description: ptr("Authentication and Authorization Core Service"),
		URL:         "http://localhost:8081",
		Status:      model.ServiceStatusActive,
	}
	if err := db.Where("slug = ?", svcAuth.Slug).FirstOrCreate(&svcAuth).Error; err != nil {
		slog.Error("Failed to seed auth service", "error", err)
		return
	}

	// 3. Create Service (CMS Engine)
	svcCMS := model.Service{
		Name:        "CMS Engine",
		Slug:        "cms",
		Description: ptr("Content Management System Engine"),
		URL:         "http://localhost:8080",
		Status:      model.ServiceStatusActive,
	}
	if err := db.Where("slug = ?", svcCMS.Slug).FirstOrCreate(&svcCMS).Error; err != nil {
		slog.Error("Failed to seed cms service", "error", err)
		return
	}

	// 4. Create User (super@mail.com / Paspot2024)
	passwordHash, _ := hasher.Hash("Paspot2024")
	now := time.Now()
	user := model.User{
		Email:           "super@mail.com",
		Password:        &passwordHash,
		DisplayName:     ptr("Super Administrator"),
		OrganizationID:  &org.ID,
		Status:          model.UserStatusActive,
		EmailVerifiedAt: &now,
	}
	if err := db.Where("email = ?", user.Email).FirstOrCreate(&user).Error; err != nil {
		slog.Error("Failed to seed user", "error", err)
		return
	}

	// 5. Create Role (Super Administrator)
	role := model.Role{
		Name:        "Super Administrator",
		Description: ptr("System administrator with all permissions"),
		OrgID:       &org.ID,
		IsSystem:    true,
	}
	if err := db.Where("name = ?", role.Name).FirstOrCreate(&role).Error; err != nil {
		slog.Error("Failed to seed role", "error", err)
		return
	}

	// 6. Define required permissions
	permissions := []model.Permission{
		{SvcID: svcAuth.ID, Key: "services:read", FullKey: "auth:services:read", Description: ptr("Read services")},
		{SvcID: svcAuth.ID, Key: "services:write", FullKey: "auth:services:write", Description: ptr("Write services")},
		{SvcID: svcAuth.ID, Key: "roles:read", FullKey: "auth:roles:read", Description: ptr("Read roles")},
		{SvcID: svcAuth.ID, Key: "roles:write", FullKey: "auth:roles:write", Description: ptr("Write roles")},
		{SvcID: svcAuth.ID, Key: "users:read", FullKey: "auth:users:read", Description: ptr("Read users")},
		{SvcID: svcAuth.ID, Key: "users:write", FullKey: "auth:users:write", Description: ptr("Write users")},
		{SvcID: svcAuth.ID, Key: "organization:read", FullKey: "auth:organization:read", Description: ptr("Read organizations")},
		{SvcID: svcAuth.ID, Key: "organization:write", FullKey: "auth:organization:write", Description: ptr("Write organizations")},
		{SvcID: svcAuth.ID, Key: "organization:create", FullKey: "auth:organization:create", Description: ptr("Create organizations")},
		{SvcID: svcAuth.ID, Key: "organization:delete", FullKey: "auth:organization:delete", Description: ptr("Delete organizations")},
		{SvcID: svcAuth.ID, Key: "organization:restore", FullKey: "auth:organization:restore", Description: ptr("Restore organizations")},

		// Optional CMS default permissions for this super admin
		{SvcID: svcCMS.ID, Key: "navigations:read", FullKey: "cms:navigations:read", Description: ptr("Read navigations")},
		{SvcID: svcCMS.ID, Key: "navigations:write", FullKey: "cms:navigations:write", Description: ptr("Write navigations")},
		{SvcID: svcCMS.ID, Key: "navigations:edit", FullKey: "cms:navigations:edit", Description: ptr("Edit navigations")},
		{SvcID: svcCMS.ID, Key: "navigations:delete", FullKey: "cms:navigations:delete", Description: ptr("Delete navigations")},
		{SvcID: svcCMS.ID, Key: "navigations:restore", FullKey: "cms:navigations:restore", Description: ptr("Restore navigations")},
		{SvcID: svcCMS.ID, Key: "sections:read", FullKey: "cms:sections:read", Description: ptr("Read sections")},
		{SvcID: svcCMS.ID, Key: "sections:write", FullKey: "cms:sections:write", Description: ptr("Write sections")},
		{SvcID: svcCMS.ID, Key: "sections:edit", FullKey: "cms:sections:edit", Description: ptr("Edit sections")},
		{SvcID: svcCMS.ID, Key: "sections:delete", FullKey: "cms:sections:delete", Description: ptr("Delete sections")},
		{SvcID: svcCMS.ID, Key: "sections:restore", FullKey: "cms:sections:restore", Description: ptr("Restore sections")},
		{SvcID: svcCMS.ID, Key: "sections:publish", FullKey: "cms:sections:publish", Description: ptr("Publish sections")},
		{SvcID: svcCMS.ID, Key: "media:read", FullKey: "cms:media:read", Description: ptr("Read media")},
		{SvcID: svcCMS.ID, Key: "media:write", FullKey: "cms:media:write", Description: ptr("Write media")},
		{SvcID: svcCMS.ID, Key: "media:edit", FullKey: "cms:media:edit", Description: ptr("Edit media")},
		{SvcID: svcCMS.ID, Key: "media:delete", FullKey: "cms:media:delete", Description: ptr("Delete media")},
		{SvcID: svcCMS.ID, Key: "media:restore", FullKey: "cms:media:restore", Description: ptr("Restore media")},
		{SvcID: svcCMS.ID, Key: "articles:read", FullKey: "cms:articles:read", Description: ptr("Read articles")},
		{SvcID: svcCMS.ID, Key: "articles:write", FullKey: "cms:articles:write", Description: ptr("Write articles")},
		{SvcID: svcCMS.ID, Key: "articles:edit", FullKey: "cms:articles:edit", Description: ptr("Edit articles")},
		{SvcID: svcCMS.ID, Key: "articles:delete", FullKey: "cms:articles:delete", Description: ptr("Delete articles")},
		{SvcID: svcCMS.ID, Key: "articles:restore", FullKey: "cms:articles:restore", Description: ptr("Restore articles")},
		{SvcID: svcCMS.ID, Key: "settings:read", FullKey: "cms:settings:read", Description: ptr("Read settings")},
		{SvcID: svcCMS.ID, Key: "settings:write", FullKey: "cms:settings:write", Description: ptr("Write settings")},
		{SvcID: svcCMS.ID, Key: "settings:edit", FullKey: "cms:settings:edit", Description: ptr("Edit settings")},
		{SvcID: svcCMS.ID, Key: "settings:delete", FullKey: "cms:settings:delete", Description: ptr("Delete settings")},
		{SvcID: svcCMS.ID, Key: "settings:restore", FullKey: "cms:settings:restore", Description: ptr("Restore settings")},
		{SvcID: svcCMS.ID, Key: "schools:read", FullKey: "cms:schools:read", Description: ptr("Read schools")},
		{SvcID: svcCMS.ID, Key: "schools:write", FullKey: "cms:schools:write", Description: ptr("Write schools")},
		{SvcID: svcCMS.ID, Key: "schools:edit", FullKey: "cms:schools:edit", Description: ptr("Edit schools")},
		{SvcID: svcCMS.ID, Key: "schools:delete", FullKey: "cms:schools:delete", Description: ptr("Delete schools")},
		{SvcID: svcCMS.ID, Key: "schools:restore", FullKey: "cms:schools:restore", Description: ptr("Restore schools")},
		{SvcID: svcCMS.ID, Key: "categories:read", FullKey: "cms:categories:read", Description: ptr("Read categories")},
		{SvcID: svcCMS.ID, Key: "categories:write", FullKey: "cms:categories:write", Description: ptr("Write categories")},
		{SvcID: svcCMS.ID, Key: "categories:edit", FullKey: "cms:categories:edit", Description: ptr("Edit categories")},
		{SvcID: svcCMS.ID, Key: "categories:delete", FullKey: "cms:categories:delete", Description: ptr("Delete categories")},
		{SvcID: svcCMS.ID, Key: "categories:restore", FullKey: "cms:categories:restore", Description: ptr("Restore categories")},
	}

	// 7. Insert Permissions and bind to Role
	for _, p := range permissions {
		var existing model.Permission
		if err := db.Where("full_key = ?", p.FullKey).FirstOrCreate(&existing, p).Error; err != nil {
			slog.Error("Failed to seed permission", "full_key", p.FullKey, "error", err)
			continue
		}

		rolePerm := model.RolePermission{
			RoleID:       role.ID,
			PermissionID: existing.ID,
		}
		db.Where("role_id = ? AND permission_id = ?", role.ID, existing.ID).FirstOrCreate(&rolePerm)
	}

	// 8. Bind User to Role
	userRole := model.UserRole{
		UserUUID: user.UUID,
		RoleID:   role.ID,
		OrgID:    org.ID,
		Status:   model.UserRoleStatusActive,
	}
	if err := db.Where("user_uuid = ? AND role_id = ?", user.UUID, role.ID).FirstOrCreate(&userRole).Error; err != nil {
		slog.Error("Failed to bind user to role", "error", err)
	}

	// 9. Bind User to Organization
	membership := model.Membership{
		UserUUID: user.UUID,
		OrgID:    org.ID,
		Status:   model.MembershipStatusActive,
	}
	if err := db.Where("user_uuid = ? AND org_id = ?", user.UUID, org.ID).FirstOrCreate(&membership).Error; err != nil {
		slog.Error("Failed to bind user to organization", "error", err)
	}

	slog.Info("Seeder completed successfully")
}

func ptr(s string) *string {
	return &s
}
