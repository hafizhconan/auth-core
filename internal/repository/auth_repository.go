package repository

import (
	"time"

	"github.com/visea-hive/auth-core/internal/model"
	"gorm.io/gorm"
)

// AuthRepository defines the interface for auth-related database operations.
type AuthRepository interface {
	// User Lookup
	GetUserByEmail(db *gorm.DB, email string) (*model.User, error)
	GetActiveUserRole(db *gorm.DB, userUUID string, orgID uint) (*model.UserRole, error)

	// Device
	FindOrCreateDevice(db *gorm.DB, userUUID string, fingerprint string, platform model.DevicePlatform, userAgent *string, deviceName *string) (*model.Device, error)

	// Email Verification
	CreateEmailVerification(db *gorm.DB, ev *model.EmailVerification) error
	GetEmailVerificationByTokenHash(db *gorm.DB, tokenHash string) (*model.EmailVerification, error)
	UpdateEmailVerification(db *gorm.DB, ev *model.EmailVerification) error

	// Session & Refresh Token
	CreateSession(db *gorm.DB, session *model.Session) error
	GetSessionByID(db *gorm.DB, id uint) (*model.Session, error)
	CreateRefreshToken(db *gorm.DB, rt *model.RefreshToken) error
	GetRefreshTokenByTokenHash(db *gorm.DB, tokenHash string) (*model.RefreshToken, error)

	// Login Attempts
	CreateLoginAttempt(db *gorm.DB, loginAttempt *model.LoginAttempt) error
	UpdateUserLastLogin(db *gorm.DB, userID uint) error

	// OTP Challenges
	CreateOTPChallenge(db *gorm.DB, otp *model.OTPChallenge) error
	GetOTPChallengeByID(db *gorm.DB, id uint) (*model.OTPChallenge, error)
	IncrementOTPAttempts(db *gorm.DB, id uint) error
	MarkOTPUsed(db *gorm.DB, id uint) error
	UpdateSession(db *gorm.DB, session *model.Session) error
	UpdateRefreshToken(db *gorm.DB, rt *model.RefreshToken) error
	RevokeRefreshTokenFamily(db *gorm.DB, family string) error

	// Password Reset Token
	CreatePasswordResetToken(db *gorm.DB, token *model.PasswordResetToken) error
	GetActivePasswordResetToken(db *gorm.DB, userUUID string) (*model.PasswordResetToken, error)
	GetPasswordResetTokenByHash(db *gorm.DB, tokenHash string) (*model.PasswordResetToken, error)
	UpdatePasswordResetToken(db *gorm.DB, token *model.PasswordResetToken) error

	// Session & Token Revocation
	RevokeSessionsByUserUUID(db *gorm.DB, userUUID string, reason model.RevokeReason) ([]uint, error)
	RevokeRefreshTokensBySessionIDs(db *gorm.DB, sessionIDs []uint) error
}

type authRepository struct {
	db *gorm.DB
}

// NewAuthRepository creates a new instance of AuthRepository.
func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{db: db}
}

func (r *authRepository) GetUserByEmail(db *gorm.DB, email string) (*model.User, error) {
	var user model.User
	if err := db.Preload("Organization").Where("email = ?", email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *authRepository) GetActiveUserRole(db *gorm.DB, userUUID string, orgID uint) (*model.UserRole, error) {
	var userRole model.UserRole
	query := db.Preload("Role").Preload("Organization").
		Where("user_uuid = ? AND status = ?", userUUID, model.UserRoleStatusActive).
		Where("expires_at IS NULL OR expires_at > ?", time.Now())

	if orgID > 0 {
		query = query.Where("org_id = ?", orgID)
	}

	if err := query.Order("created_at ASC").First(&userRole).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &userRole, nil
}

func (r *authRepository) FindOrCreateDevice(db *gorm.DB, userUUID string, fingerprint string, platform model.DevicePlatform, userAgent *string, deviceName *string) (*model.Device, error) {
	var device model.Device
	now := time.Now()

	err := db.Where("user_uuid = ? AND device_fingerprint = ?", userUUID, fingerprint).First(&device).Error
	if err == nil {
		// Device exists — update last_seen_at and user_agent
		updates := map[string]interface{}{
			"last_seen_at": now,
			"platform":     platform,
		}
		if userAgent != nil {
			updates["user_agent"] = *userAgent
		}
		db.Model(&device).Updates(updates)
		return &device, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// Create new device
	device = model.Device{
		UserUUID:          userUUID,
		DeviceFingerprint: fingerprint,
		Platform:          platform,
		UserAgent:         userAgent,
		LastSeenAt:        &now,
	}
	if err := db.Create(&device).Error; err != nil {
		return nil, err
	}
	return &device, nil
}

func (r *authRepository) CreateEmailVerification(db *gorm.DB, ev *model.EmailVerification) error {
	return db.Create(ev).Error
}

func (r *authRepository) GetEmailVerificationByTokenHash(db *gorm.DB, tokenHash string) (*model.EmailVerification, error) {
	var ev model.EmailVerification
	if err := db.Where("token_hash = ?", tokenHash).First(&ev).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &ev, nil
}

func (r *authRepository) UpdateEmailVerification(db *gorm.DB, ev *model.EmailVerification) error {
	return db.Save(ev).Error
}

func (r *authRepository) CreateSession(db *gorm.DB, session *model.Session) error {
	return db.Create(session).Error
}

func (r *authRepository) GetSessionByID(db *gorm.DB, id uint) (*model.Session, error) {
	var session model.Session
	if err := db.First(&session, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &session, nil
}

func (r *authRepository) CreateRefreshToken(db *gorm.DB, rt *model.RefreshToken) error {
	return db.Create(rt).Error
}

func (r *authRepository) GetRefreshTokenByTokenHash(db *gorm.DB, tokenHash string) (*model.RefreshToken, error) {
	var rt model.RefreshToken
	if err := db.Where("token_hash = ?", tokenHash).First(&rt).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &rt, nil
}

// --- Password Reset Token Methods (from BL-0012) ---

func (r *authRepository) CreatePasswordResetToken(db *gorm.DB, token *model.PasswordResetToken) error {
	return db.Create(token).Error
}

func (r *authRepository) GetActivePasswordResetToken(db *gorm.DB, userUUID string) (*model.PasswordResetToken, error) {
	var token model.PasswordResetToken
	err := db.Where("user_uuid = ? AND used_at IS NULL AND expires_at > ?", userUUID, time.Now()).
		Order("created_at DESC").
		First(&token).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &token, nil
}

func (r *authRepository) GetPasswordResetTokenByHash(db *gorm.DB, tokenHash string) (*model.PasswordResetToken, error) {
	var token model.PasswordResetToken
	if err := db.Where("token_hash = ?", tokenHash).First(&token).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &token, nil
}

func (r *authRepository) UpdatePasswordResetToken(db *gorm.DB, token *model.PasswordResetToken) error {
	return db.Save(token).Error
}

func (r *authRepository) RevokeSessionsByUserUUID(db *gorm.DB, userUUID string, reason model.RevokeReason) ([]uint, error) {
	var sessionIDs []uint
	// Find active sessions first
	if err := db.Model(&model.Session{}).
		Where("user_uuid = ? AND revoked_at IS NULL", userUUID).
		Pluck("id", &sessionIDs).Error; err != nil {
		return nil, err
	}
	if len(sessionIDs) == 0 {
		return nil, nil
	}
	// Revoke all active sessions
	now := time.Now()
	if err := db.Model(&model.Session{}).
		Where("id IN ?", sessionIDs).
		Updates(map[string]interface{}{
			"revoked_at":    now,
			"revoke_reason": reason,
		}).Error; err != nil {
		return nil, err
	}
	return sessionIDs, nil
}

func (r *authRepository) RevokeRefreshTokensBySessionIDs(db *gorm.DB, sessionIDs []uint) error {
	if len(sessionIDs) == 0 {
		return nil
	}
	now := time.Now()
	return db.Model(&model.RefreshToken{}).
		Where("session_id IN ? AND revoked_at IS NULL", sessionIDs).
		Update("revoked_at", now).Error
}

// --- OTP & Login Attempt Methods (from v0.0.1) ---

func (r *authRepository) CreateLoginAttempt(db *gorm.DB, loginAttempt *model.LoginAttempt) error {
	return db.Create(loginAttempt).Error
}

func (r *authRepository) UpdateUserLastLogin(db *gorm.DB, userID uint) error {
	return db.Model(&model.User{}).Where("id = ?", userID).Update("last_login_at", time.Now()).Error
}

func (r *authRepository) CreateOTPChallenge(db *gorm.DB, otp *model.OTPChallenge) error {
	return db.Create(otp).Error
}

func (r *authRepository) GetOTPChallengeByID(db *gorm.DB, id uint) (*model.OTPChallenge, error) {
	var otp model.OTPChallenge
	if err := db.First(&otp, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &otp, nil
}

func (r *authRepository) IncrementOTPAttempts(db *gorm.DB, id uint) error {
	return db.Model(&model.OTPChallenge{}).Where("id = ?", id).
		Update("attempts", gorm.Expr("attempts + 1")).Error
}

func (r *authRepository) MarkOTPUsed(db *gorm.DB, id uint) error {
	now := time.Now()
	return db.Model(&model.OTPChallenge{}).Where("id = ?", id).
		Update("used_at", now).Error
}

func (r *authRepository) UpdateSession(db *gorm.DB, session *model.Session) error {
	return db.Save(session).Error
}

func (r *authRepository) UpdateRefreshToken(db *gorm.DB, rt *model.RefreshToken) error {
	return db.Save(rt).Error
}

func (r *authRepository) RevokeRefreshTokenFamily(db *gorm.DB, family string) error {
	return db.Model(&model.RefreshToken{}).
		Where("family = ? AND revoked_at IS NULL", family).
		Update("revoked_at", gorm.Expr("NOW()")).Error
}