package service

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/visea-hive/auth-core/internal/model"
	"github.com/visea-hive/auth-core/internal/repository"
	"github.com/visea-hive/auth-core/internal/request"
	"github.com/visea-hive/auth-core/internal/response"
	"github.com/visea-hive/auth-core/pkg/crypto"
	"github.com/visea-hive/auth-core/pkg/jwt"
	"github.com/visea-hive/auth-core/pkg/logger"
	"github.com/visea-hive/auth-core/pkg/mail"
	"github.com/visea-hive/auth-core/pkg/messages"
	"github.com/visea-hive/auth-core/pkg/validate"
	"gorm.io/gorm"
)

// AuthService defines the interface for authentication and registration logic.
type AuthService interface {
	Register(ctx context.Context, req request.RegisterRequest, lang string, ip string) (response.RegisterResponse, error)
	VerifyEmail(ctx context.Context, rawToken string, ip string, userAgent string) (response.TokenResponse, error)
	CheckRegistrationRateLimit(ctx context.Context, ip string) error
	ForgotPassword(ctx context.Context, req request.ForgotPasswordRequest, lang string, ip string) error
	CheckForgotPasswordRateLimit(ctx context.Context, ip string) error
	ResetPassword(ctx context.Context, req request.ResetPasswordRequest, ip string) error
	CheckResetPasswordRateLimit(ctx context.Context, ip string) error
	Login(req request.LoginRequest, lang string, ip string, userAgent string) (*response.LoginResponse, error)
	VerifyMFA(req request.MFAVerifyRequest, ip string, userAgent string) (*response.LoginResponse, error)
	RequestPasswordlessOTP(ctx context.Context, email string, lang string, ip string) (*response.OTPRequestResponse, error)
	VerifyPasswordlessOTP(req request.MFAVerifyRequest, ip string, userAgent string) (*response.LoginResponse, error)
	InviteUser(ctx context.Context, req request.InviteUserRequest, lang string) (response.InviteUserResponse, error)
	GetInviteDetails(ctx context.Context, rawToken string) (response.InviteDetailsResponse, error)
	RegisterInvited(ctx context.Context, req request.AcceptInviteRequest, ip string, userAgent string) (response.TokenResponse, error)
	Refresh(ctx context.Context, req request.RefreshTokenRequest, lang string, ip string) (response.TokenResponse, error)
	GetProfile(ctx context.Context, userUUID string) (*response.UserDTO, error)
	UpdateProfile(ctx context.Context, userUUID string, req request.UpdateProfileRequest) (*response.UserDTO, error)
}

type authService struct {
	db       *gorm.DB
	rdb      *redis.Client
	userRepo repository.UserRepository
	authRepo repository.AuthRepository
	jwt      jwt.Manager
	hasher   crypto.Hasher
	log      *logger.Logger
	appName  string
	appURL   string
}

const (
	rateLimitMaxAttempts = 10
	rateLimitWindowSecs  = 15 * 60 // 15 minutes
	otpMaxAttempts       = 5
	sessionTTLHours      = 24
	refreshTokenTTLDays  = 30
)

// NewAuthService creates a new instance of AuthService.
func NewAuthService(
	db *gorm.DB,
	rdb *redis.Client,
	userRepo repository.UserRepository,
	authRepo repository.AuthRepository,
	jwt jwt.Manager,
	hasher crypto.Hasher,
	log *logger.Logger,
	appName string,
	appURL string,
) AuthService {
	return &authService{
		db:       db,
		rdb:      rdb,
		userRepo: userRepo,
		authRepo: authRepo,
		jwt:      jwt,
		hasher:   hasher,
		log:      log,
		appName:  appName,
		appURL:   appURL,
	}
}

func (s *authService) CheckRegistrationRateLimit(ctx context.Context, ip string) error {
	key := fmt.Sprintf("signups:%s", ip)
	count, err := s.rdb.Incr(ctx, key).Result()
	if err != nil {
		s.log.Error("[AUTH-01.01] Redis failed to increment registration rate limit", "error", err, "ip", ip)
		return err
	}
	if count == 1 {
		s.rdb.Expire(ctx, key, 1*time.Hour)
	}
	if count > 5 {
		return messages.ErrTooManyRequests
	}
	return nil
}

func (s *authService) Register(ctx context.Context, req request.RegisterRequest, lang string, ip string) (response.RegisterResponse, error) {

	// Validate email availability
	existing, err := s.userRepo.GetByEmail(s.db, req.Email)
	if err != nil {
		return response.RegisterResponse{}, err
	}
	if existing != nil {
		return response.RegisterResponse{}, messages.ErrEmailAlreadyExists
	}

	// Hash Password
	passwordHash, err := s.hasher.Hash(req.Password)
	if err != nil {
		s.log.Error("[AUTH-01.02] Failed to hash user password during registration", "error", err)
		return response.RegisterResponse{}, err
	}

	var userUUID string
	var rawToken string
	var tokenHashStr string

	err = s.db.Transaction(func(db *gorm.DB) error {
		// Create User (pending)
		user := &model.User{
			Email:       req.Email,
			Password:    &passwordHash,
			DisplayName: &req.DisplayName,
			Status:      model.UserStatusPending,
		}
		user.UUID = model.GenerateUUIDv7()
		user.CreatedBy = user.UUID // creator is the user themselves during signup

		if err := s.userRepo.Create(db, user); err != nil {
			return err
		}
		userUUID = user.UUID

		// Generate Secure Random Email Verification Token
		var err error
		rawToken, tokenHashStr, err = crypto.NewToken()
		if err != nil {
			return err
		}

		verification := &model.EmailVerification{
			UserUUID:  user.UUID,
			TokenHash: tokenHashStr,
			ExpiresAt: time.Now().Add(24 * time.Hour),
		}

		if err := s.authRepo.CreateEmailVerification(db, verification); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		s.log.Error("[AUTH-01.03] Registration transaction failed", "error", err)
		return response.RegisterResponse{}, err
	}

	// Send Email (Async)
	go func() {
		body := mail.VerifyEmailBody(s.appName, lang, req.DisplayName, fmt.Sprintf("%s/api/v1/auth/verify-email?token=%s", s.appURL, rawToken))
		if err := mail.Send(req.Email, messages.Translate(lang, messages.EmailSubjectVerify), body); err != nil {
			s.log.Error("[AUTH-01.04] Failed to send verification email", "email", req.Email, "error", err)
		}
	}()

	return response.RegisterResponse{
		UserUUID: userUUID,
		Message:  messages.Translate(lang, messages.SuccessRegister),
	}, nil
}

func (s *authService) InviteUser(ctx context.Context, req request.InviteUserRequest, lang string) (response.InviteUserResponse, error) {
	// Validate email availability
	existing, err := s.userRepo.GetByEmail(s.db, req.Email)
	if err != nil {
		return response.InviteUserResponse{}, err
	}
	if existing != nil {
		return response.InviteUserResponse{}, messages.ErrUserAlreadyInOrganization
	}

	var rawToken string
	var tokenHashStr string
	var userUUID string

	err = s.db.Transaction(func(db *gorm.DB) error {
		// Create User (pending)
		user := &model.User{
			Email:  req.Email,
			Status: model.UserStatusPending,
		}
		user.UUID = model.GenerateUUIDv7()

		if err := s.userRepo.Create(db, user); err != nil {
			return err
		}
		userUUID = user.UUID

		// Generate Secure Random Email Verification Token
		var err error
		rawToken, tokenHashStr, err = crypto.NewToken()
		if err != nil {
			return err
		}

		verification := &model.EmailVerification{
			UserUUID:  user.UUID,
			TokenHash: tokenHashStr,
			ExpiresAt: time.Now().Add(24 * time.Hour),
		}

		if err := s.authRepo.CreateEmailVerification(db, verification); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		s.log.Error("[AUTH-INVITE-01] Invite transaction failed", "error", err)
		return response.InviteUserResponse{}, err
	}

	// Send Email (Async)
	go func() {
		body := mail.InviteEmailBody(s.appName, lang, req.Email, fmt.Sprintf("%s/auth/accept-invite?token=%s", s.appURL, rawToken))
		if err := mail.Send(req.Email, messages.Translate(lang, messages.EmailSubjectInvite), body); err != nil {
			s.log.Error("[AUTH-INVITE-02] Failed to send invite email", "email", req.Email, "error", err)
		}
	}()

	return response.InviteUserResponse{
		UserUUID: userUUID,
		Status:   "invited",
	}, nil
}

func (s *authService) GetInviteDetails(ctx context.Context, rawToken string) (response.InviteDetailsResponse, error) {
	tokenHashStr := crypto.HashToken(rawToken)

	verification, err := s.authRepo.GetEmailVerificationByTokenHash(s.db, tokenHashStr)
	if err != nil {
		return response.InviteDetailsResponse{}, err
	}

	if verification == nil || time.Now().After(verification.ExpiresAt) || verification.VerifiedAt != nil {
		return response.InviteDetailsResponse{}, messages.ErrInviteExpiredOrInvalid
	}

	user, err := s.userRepo.GetByUUID(s.db, verification.UserUUID)
	if err != nil {
		return response.InviteDetailsResponse{}, err
	}
	if user == nil {
		return response.InviteDetailsResponse{}, messages.ErrInviteExpiredOrInvalid
	}

	return response.InviteDetailsResponse{
		Email:               user.Email,
		RequiresPasswordSet: true,
	}, nil
}

func (s *authService) RegisterInvited(ctx context.Context, req request.AcceptInviteRequest, ip string, userAgent string) (response.TokenResponse, error) {
	tokenHashStr := crypto.HashToken(req.Token)

	verification, err := s.authRepo.GetEmailVerificationByTokenHash(s.db, tokenHashStr)
	if err != nil {
		return response.TokenResponse{}, err
	}

	if verification == nil || time.Now().After(verification.ExpiresAt) || verification.VerifiedAt != nil {
		return response.TokenResponse{}, messages.ErrInviteExpiredOrInvalid
	}

	user, err := s.userRepo.GetByUUID(s.db, verification.UserUUID)
	if err != nil {
		return response.TokenResponse{}, err
	}
	if user == nil {
		return response.TokenResponse{}, messages.ErrInviteExpiredOrInvalid
	}

	passwordHash, err := s.hasher.Hash(req.Password)
	if err != nil {
		s.log.Error("[AUTH-INVITE-03] Failed to hash user password during invite registration", "error", err)
		return response.TokenResponse{}, err
	}

	var tokenResp response.TokenResponse

	err = s.db.Transaction(func(db *gorm.DB) error {
		now := time.Now()

		// 1. Update User
		user.Password = &passwordHash
		user.DisplayName = &req.DisplayName
		user.EmailVerifiedAt = &now
		user.Status = model.UserStatusActive

		if err := s.userRepo.Update(db, user); err != nil {
			return err
		}

		// 2. Update Verification record
		verification.VerifiedAt = &now
		if err := s.authRepo.UpdateEmailVerification(db, verification); err != nil {
			return err
		}

		// 3. Issue Token Pair
		tokenResp, err = s.issueTokenResponse(db, user, ip, userAgent)
		return err
	})

	if err != nil {
		s.log.Error("[AUTH-INVITE-04] Register invited transaction failed", "error", err)
		return response.TokenResponse{}, err
	}

	return tokenResp, nil
}

func (s *authService) VerifyEmail(ctx context.Context, rawToken string, ip string, userAgent string) (response.TokenResponse, error) {
	tokenHashStr := crypto.HashToken(rawToken)

	verification, err := s.authRepo.GetEmailVerificationByTokenHash(s.db, tokenHashStr)
	if err != nil {
		return response.TokenResponse{}, err
	}

	if verification == nil {
		return response.TokenResponse{}, messages.ErrInvalidVerificationLink
	}

	if time.Now().After(verification.ExpiresAt) {
		return response.TokenResponse{}, messages.ErrVerificationLinkExpired
	}

	if verification.VerifiedAt != nil {
		return response.TokenResponse{}, messages.ErrAlreadyVerified
	}

	var tokenResp response.TokenResponse

	err = s.db.Transaction(func(db *gorm.DB) error {
		// 1. Update User
		user, err := s.userRepo.GetByUUID(db, verification.UserUUID)
		if err != nil {
			return err
		}
		now := time.Now()
		user.EmailVerifiedAt = &now
		user.Status = model.UserStatusActive
		if err := s.userRepo.Update(db, user); err != nil {
			return err
		}

		// 2. Update Verification record
		verification.VerifiedAt = &now
		if err := s.authRepo.UpdateEmailVerification(db, verification); err != nil {
			return err
		}

		// 3. Issue Token Pair
		tokenResp, err = s.issueTokenResponse(db, user, ip, userAgent)
		return err
	})

	if err != nil {
		s.log.Error("[AUTH-02.01] VerifyEmail transaction failed", "error", err)
		return response.TokenResponse{}, err
	}

	return tokenResp, nil
}

// issueTokenResponse orchestrates the creation of a session, refresh token, and access token.
func (s *authService) issueTokenResponse(db *gorm.DB, user *model.User, ip, userAgent string) (response.TokenResponse, error) {
	// 1. Create Session
	session, err := s.createSession(db, user.UUID, ip, userAgent)
	if err != nil {
		s.log.Error("[AUTH-03.01] Failed to create session during token issuance", "error", err, "userUUID", user.UUID)
		return response.TokenResponse{}, err
	}

	// 2. Create Refresh Token
	rtValue, _, err := s.createRefreshToken(db, session.ID)
	if err != nil {
		s.log.Error("[AUTH-03.02] Failed to create refresh token during token issuance", "error", err, "sessionID", session.ID)
		return response.TokenResponse{}, err
	}

	// 3. Create Access Token (JWT)
	accessToken, err := s.createAccessToken(user, session.ID)
	if err != nil {
		s.log.Error("[AUTH-03.03] Failed to create access token during token issuance", "error", err, "sessionID", session.ID)
		return response.TokenResponse{}, err
	}

	return response.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: rtValue,
		ExpiresIn:    15 * 60, // 15 mins
	}, nil
}

func (s *authService) createAccessToken(user *model.User, sessionID uint) (string, error) {
	var orgID uint
	if user.OrganizationID != nil {
		orgID = *user.OrganizationID
	}

	userRole, err := s.authRepo.GetActiveUserRole(s.db, user.UUID, orgID)
	if err != nil {
		slog.Error("createAccessToken: failed to get user role", "user_uuid", user.UUID, "error", err)
	}

	var activeOrgID uint
	var activeOrgName string
	var activeRoleID uint
	var activeRoleName string

	if userRole != nil {
		activeRoleID = userRole.RoleID
		activeRoleName = userRole.Role.Name
		activeOrgID = userRole.OrgID
		if userRole.Organization.ID != 0 {
			activeOrgName = userRole.Organization.Name
		}
	}

	displayName := ""
	if user.DisplayName != nil {
		displayName = *user.DisplayName
	}

	// 1. Build Access Token (JWT) Claims
	claims := jwt.Claims{
		UserUUID:       user.UUID,
		Name:           displayName,
		Email:          user.Email,
		AvatarURL:      user.AvatarURL,
		SessionID:      strconv.FormatUint(uint64(sessionID), 10),
		ActiveOrgID:    activeOrgID,
		ActiveOrgName:  activeOrgName,
		ActiveRoleID:   activeRoleID,
		ActiveRoleName: activeRoleName,
	}

	// 2. Sign Access Token
	return s.jwt.Sign(claims)
}

// createSession creates a new session record in the database.
func (s *authService) createSession(db *gorm.DB, userUUID string, ip, userAgent string) (*model.Session, error) {
	session := &model.Session{
		UserUUID:  userUUID,
		IPAddress: &ip,
		UserAgent: &userAgent,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	if err := s.authRepo.CreateSession(db, session); err != nil {
		return nil, err
	}
	return session, nil
}

// createRefreshToken generates a secure family and token, stores the hash, and returns the raw values.
func (s *authService) createRefreshToken(db *gorm.DB, sessionID uint) (string, string, error) {
	familyBytes, err := crypto.GenerateRandomBytes(32)
	if err != nil {
		return "", "", err
	}
	family := crypto.SHA256Hex(familyBytes)

	tokenBytes, err := crypto.GenerateRandomBytes(32)
	if err != nil {
		return "", "", err
	}
	tokenValue := crypto.SHA256Hex(tokenBytes)
	tokenHash := crypto.HashToken(tokenValue)

	refreshToken := &model.RefreshToken{
		SessionID: sessionID,
		TokenHash: tokenHash,
		Family:    family,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}

	if err := s.authRepo.CreateRefreshToken(db, refreshToken); err != nil {
		return "", "", err
	}

	return tokenValue, family, nil
}

func (s *authService) Login(req request.LoginRequest, lang string, ip string, userAgent string) (*response.LoginResponse, error) {
	ctx := context.Background()

	// 1. Rate-limit check (Redis Increment)
	if err := s.checkLoginRateLimit(ctx, ip); err != nil {
		return nil, err
	}

	// 2. Look up user by email
	user, err := s.authRepo.GetUserByEmail(s.db, req.Email)
	if err != nil {
		slog.Error("Login: failed to query user", "email", req.Email, "error", err)
		return nil, messages.ErrInternalServer
	}
	if user == nil {
		s.logAttempt(req.Email, ip, &userAgent, false, loginFailure(model.LoginFailureNoAccount), nil)
		return nil, messages.ErrInvalidCredentials
	}

	// 3. Verify password (argon2id)
	if user.Password == nil {
		s.logAttempt(req.Email, ip, &userAgent, false, loginFailure(model.LoginFailureBadPassword), &user.UUID)
		return nil, messages.ErrInvalidCredentials
	}

	match, err := s.hasher.Verify(req.Password, *user.Password)
	if err != nil {
		slog.Error("Login: password verification error", "email", req.Email, "error", err)
		return nil, messages.ErrInternalServer
	}
	if !match {
		s.logAttempt(req.Email, ip, &userAgent, false, loginFailure(model.LoginFailureBadPassword), &user.UUID)
		return nil, messages.ErrInvalidCredentials
	}

	// 4. Check account status
	if user.Status != model.UserStatusActive {
		return nil, messages.ErrAccountDisabled
	}

	// 5. MFA check
	if user.MFAEnabled {
		challenge, code, err := s.createOTPChallenge(user.UUID, ip)
		if err != nil {
			slog.Error("Login: failed to create OTP challenge", "user_id", user.ID, "error", err)
			return nil, messages.ErrInternalServer
		}

		// Send OTP email (async)
		displayName := user.Email
		if user.DisplayName != nil {
			displayName = *user.DisplayName
		}
		go func() {
			body := mail.OTPEmailBody(s.appName, lang, displayName, code)
			if err := mail.Send(user.Email, messages.Translate(lang, messages.EmailSubjectOTP), body); err != nil {
				slog.Error("Login: failed to send OTP email", "email", user.Email, "error", err)
			}
		}()

		return &response.LoginResponse{
			MFARequired: true,
			ChallengeID: &challenge.ID,
			ExpiresIn:   int(time.Until(challenge.ExpiresAt).Seconds()),
		}, nil
	}

	// 6. Create device, session, refresh token & sign JWT
	return s.completeLogin(user, req, ip, userAgent)
}

func (s *authService) VerifyMFA(req request.MFAVerifyRequest, ip string, userAgent string) (*response.LoginResponse, error) {
	// 1. Fetch challenge
	challenge, err := s.authRepo.GetOTPChallengeByID(s.db, req.ChallengeID)
	if err != nil {
		slog.Error("VerifyMFA: failed to fetch challenge", "challenge_id", req.ChallengeID, "error", err)
		return nil, messages.ErrInternalServer
	}
	if challenge == nil {
		return nil, messages.ErrOTPExpired
	}

	// 2. Check expiry & max attempts
	if time.Now().After(challenge.ExpiresAt) || challenge.Attempts >= otpMaxAttempts || challenge.UsedAt != nil {
		if challenge.UsedAt == nil {
			_ = s.authRepo.MarkOTPUsed(s.db, challenge.ID)
		}
		return nil, messages.ErrOTPExpired
	}

	// 3. Verify OTP code (argon2id)
	match, err := s.hasher.Verify(req.OTPCode, challenge.CodeHash)
	if err != nil {
		slog.Error("VerifyMFA: OTP verification error", "challenge_id", req.ChallengeID, "error", err)
		return nil, messages.ErrInternalServer
	}
	if !match {
		_ = s.authRepo.IncrementOTPAttempts(s.db, challenge.ID)
		s.logAttempt("", ip, &userAgent, false, loginFailure(model.LoginFailureMFAFailed), &challenge.UserUUID)
		return nil, messages.ErrOTPInvalid
	}

	// 4. Mark OTP as used
	if err := s.authRepo.MarkOTPUsed(s.db, challenge.ID); err != nil {
		slog.Error("VerifyMFA: failed to mark OTP used", "challenge_id", req.ChallengeID, "error", err)
		return nil, messages.ErrInternalServer
	}

	// 5. Fetch user and complete login
	var user model.User
	if err := s.db.Preload("Organization").Where("uuid = ?", challenge.UserUUID).First(&user).Error; err != nil {
		slog.Error("VerifyMFA: failed to fetch user", "user_uuid", challenge.UserUUID, "error", err)
		return nil, messages.ErrInternalServer
	}

	loginReq := request.LoginRequest{
		Email:             user.Email,
		DeviceFingerprint: req.DeviceFingerprint,
		Platform:          req.Platform,
		DeviceName:        req.DeviceName,
	}

	return s.completeLogin(&user, loginReq, ip, userAgent)
}

// completeLogin performs the post-authentication steps: device upsert, session
// creation, refresh token creation, JWT signing, and login attempt logging.
func (s *authService) completeLogin(user *model.User, req request.LoginRequest, ip string, userAgent string) (*response.LoginResponse, error) {
	var resp *response.LoginResponse

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Get device platform
		platform := model.DevicePlatform(req.Platform)
		var deviceName *string
		if req.DeviceName != "" {
			deviceName = &req.DeviceName
		}

		device, err := s.authRepo.FindOrCreateDevice(tx, user.UUID, req.DeviceFingerprint, platform, &userAgent, deviceName)
		if err != nil {
			slog.Error("Login: failed to upsert device", "user_id", user.ID, "error", err)
			return messages.ErrInternalServer
		}

		// Resolve user's active role & org for JWT claims
		var orgID uint
		if user.OrganizationID != nil {
			orgID = *user.OrganizationID
		}

		userRole, err := s.authRepo.GetActiveUserRole(tx, user.UUID, orgID)
		if err != nil {
			slog.Error("Login: failed to get user role", "user_id", user.ID, "error", err)
			return messages.ErrInternalServer
		}

		var activeOrgID uint
		var activeOrgName string
		var activeRoleID uint
		var activeRoleName string

		if userRole != nil {
			activeRoleID = userRole.RoleID
			activeRoleName = userRole.Role.Name
			activeOrgID = userRole.OrgID
			if userRole.Organization.ID != 0 {
				activeOrgName = userRole.Organization.Name
			}
		}

		// Session
		session := &model.Session{
			UserUUID:  user.UUID,
			OrgID:     nilUint(activeOrgID),
			DeviceID:  &device.ID,
			IPAddress: &ip,
			UserAgent: &userAgent,
			ExpiresAt: time.Now().Add(sessionTTLHours * time.Hour),
		}
		if err := s.authRepo.CreateSession(tx, session); err != nil {
			slog.Error("Login: failed to create session", "user_id", user.ID, "error", err)
			return messages.ErrInternalServer
		}

		// Refresh Token
		rawToken, err := crypto.GenerateRandomBytes(32)
		if err != nil {
			slog.Error("Login: failed to generate refresh token", "error", err)
			return messages.ErrInternalServer
		}
		plainRefreshToken := crypto.SHA256Hex(rawToken)
		storedHash := crypto.HashToken(plainRefreshToken)
		family := uuid.Must(uuid.NewV7()).String()

		rt := &model.RefreshToken{
			SessionID: session.ID,
			TokenHash: storedHash,
			Family:    family,
			ExpiresAt: time.Now().Add(refreshTokenTTLDays * 24 * time.Hour),
		}
		if err := s.authRepo.CreateRefreshToken(tx, rt); err != nil {
			slog.Error("Login: failed to create refresh token", "session_id", session.ID, "error", err)
			return messages.ErrInternalServer
		}

		// JWT Access Token
		displayName := ""
		if user.DisplayName != nil {
			displayName = *user.DisplayName
		}

		claims := jwt.Claims{
			UserUUID:       user.UUID,
			Name:           displayName,
			Email:          user.Email,
			AvatarURL:      user.AvatarURL,
			SessionID:      strconv.FormatUint(uint64(session.ID), 10),
			ActiveOrgID:    activeOrgID,
			ActiveOrgName:  activeOrgName,
			ActiveRoleID:   activeRoleID,
			ActiveRoleName: activeRoleName,
		}
		accessToken, err := s.jwt.Sign(claims)
		if err != nil {
			slog.Error("Login: failed to sign JWT", "user_id", user.ID, "error", err)
			return messages.ErrInternalServer
		}

		if activeRoleID != 0 {
			permRepo := repository.NewPermissionRepository(tx)
			perms := permRepo.LoadPermissionsFromDB(tx.Statement.Context, activeRoleID)
			if len(perms) > 0 {
				cacheKey := fmt.Sprintf("role_perms:%d", activeRoleID)
				var permsIface []interface{}
				for _, p := range perms {
					permsIface = append(permsIface, p)
				}
				s.rdb.SAdd(tx.Statement.Context, cacheKey, permsIface...)
				s.rdb.Expire(tx.Statement.Context, cacheKey, 24*time.Hour)
			}
		}

		// Log successful attempt & update last_login_at
		s.logAttempt(user.Email, ip, &userAgent, true, nil, &user.UUID)
		_ = s.authRepo.UpdateUserLastLogin(tx, user.ID)

		var permissions []string
		if activeRoleID != 0 {
			permRepo := repository.NewPermissionRepository(tx)
			permissions = permRepo.LoadPermissionsFromDB(tx.Statement.Context, activeRoleID)
		}
		if permissions == nil {
			permissions = []string{}
		}

		resp = &response.LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: plainRefreshToken,
			ExpiresIn:    900, // 15 minutes in seconds
			MFARequired:  false,
			User: &response.UserDTO{
				ID:          user.ID,
				UUID:        user.UUID,
				Email:       user.Email,
				DisplayName: user.DisplayName,
				AvatarURL:   user.AvatarURL,
				Permissions: permissions,
			},
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *authService) Refresh(ctx context.Context, req request.RefreshTokenRequest, lang string, ip string) (response.TokenResponse, error) {
	lookupHash := crypto.HashToken(req.RefreshToken)

	// 1. Lookup token
	token, err := s.authRepo.GetRefreshTokenByTokenHash(s.db, lookupHash)
	if err != nil {
		return response.TokenResponse{}, err
	}
	if token == nil {
		return response.TokenResponse{}, messages.ErrRefreshTokenInvalid
	}

	// 2. Check if already revoked
	if token.RevokedAt != nil {
		return response.TokenResponse{}, messages.ErrRefreshTokenRevoked
	}

	// 3. THEFT DETECTION: Check if already used
	if token.UsedAt != nil {
		s.log.Error("[AUTH-REFRESH-01] THEFT DETECTED: Refresh token already used", "token_id", token.ID, "family", token.Family, "ip", ip)

		err = s.db.Transaction(func(db *gorm.DB) error {
			// Revoke entire family
			if err := s.authRepo.RevokeRefreshTokenFamily(db, token.Family); err != nil {
				return err
			}

			// Revoke session
			session, err := s.authRepo.GetSessionByID(db, token.SessionID)
			if err != nil {
				return err
			}
			if session != nil {
				now := time.Now()
				reason := model.RevokeReasonSuspicious
				session.RevokedAt = &now
				session.RevokeReason = &reason
				if err := s.authRepo.UpdateSession(db, session); err != nil {
					return err
				}

				// Trigger security alert email
				user, _ := s.userRepo.GetByUUID(db, session.UserUUID)
				if user != nil {
					go func() {
						body := mail.SecurityAlertBody(s.appName, lang, user.Email, "token_theft_detected")
						subject := messages.Translate(lang, messages.EmailSubjectSecurityAlert)
						if err := mail.Send(user.Email, subject, body); err != nil {
							s.log.Error("[AUTH-REFRESH-02] Failed to send security alert email", "email", user.Email, "error", err)
						}
					}()
				}

				// TODO: Insert audit_logs (action: password_reset_requested, actor_id: user.UUID, ip)
			}

			return nil
		})

		if err != nil {
			s.log.Error("[AUTH-REFRESH-03] Theft cleanup transaction failed", "error", err)
		}

		return response.TokenResponse{}, messages.ErrRefreshTokenSuspiciousDetected
	}

	// 4. Check expiration
	if time.Now().After(token.ExpiresAt) {
		return response.TokenResponse{}, messages.ErrRefreshTokenExpired
	}

	// 5. Check session validity
	session, err := s.authRepo.GetSessionByID(s.db, token.SessionID)
	if err != nil {
		return response.TokenResponse{}, err
	}
	if session == nil || session.RevokedAt != nil || time.Now().After(session.ExpiresAt) {
		return response.TokenResponse{}, messages.ErrUnauthorized // Session no longer valid
	}

	var tokenResp response.TokenResponse

	err = s.db.Transaction(func(db *gorm.DB) error {
		now := time.Now()

		// 6. Mark old token as used
		token.UsedAt = &now
		if err := s.authRepo.UpdateRefreshToken(db, token); err != nil {
			return err
		}

		// 7. Generate new refresh token
		tokenBytes, err := crypto.GenerateRandomBytes(32)
		if err != nil {
			return err
		}
		newRawValue := crypto.SHA256Hex(tokenBytes)
		newHashValue := crypto.HashToken(newRawValue)

		newToken := &model.RefreshToken{
			SessionID: token.SessionID,
			TokenHash: newHashValue,
			Family:    token.Family,
			ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
		}

		if err := s.authRepo.CreateRefreshToken(db, newToken); err != nil {
			return err
		}

		// 8. Link tokens
		token.ReplacedByID = &newToken.ID
		if err := s.authRepo.UpdateRefreshToken(db, token); err != nil {
			return err
		}

		// 9. Update session last active
		session.LastActiveAt = &now
		if err := s.authRepo.UpdateSession(db, session); err != nil {
			return err
		}

		// 10. Generate JWT
		// TODO: Select roles and permissions for user within org (for JWT claims)
		user, err := s.userRepo.GetByUUID(db, session.UserUUID)
		if err != nil {
			return err
		}

		accessToken, err := s.createAccessToken(user, session.ID)
		if err != nil {
			return err
		}

		tokenResp = response.TokenResponse{
			AccessToken:  accessToken,
			RefreshToken: newRawValue,
			ExpiresIn:    900, // 15 minutes
		}

		return nil
	})

	if err != nil {
		s.log.Error("[AUTH-REFRESH-04] Token refresh transaction failed", "error", err)
		return response.TokenResponse{}, err
	}

	// Clear rate-limit counter on successful login
	s.clearLoginRateLimit(context.Background(), ip)

	return tokenResp, nil
}

func (s *authService) CheckForgotPasswordRateLimit(ctx context.Context, ip string) error {
	key := fmt.Sprintf("pwd_reset:%s", ip)
	count, err := s.rdb.Incr(ctx, key).Result()
	if err != nil {
		s.log.Error("[AUTH-FORGOT-01] Redis failed to increment forgot password rate limit", "error", err, "ip", ip)
		return err
	}
	if count == 1 {
		s.rdb.Expire(ctx, key, 1*time.Hour)
	}
	if count > 5 {
		return messages.ErrTooManyRequests
	}
	return nil
}

func (s *authService) ForgotPassword(ctx context.Context, req request.ForgotPasswordRequest, lang string, ip string) error {
	// 1. Lookup user by email
	user, err := s.userRepo.GetByEmail(s.db, req.Email)
	if err != nil {
		s.log.Error("[AUTH-FORGOT-02] Failed to lookup user for forgot password", "error", err)
		return nil // always return nil (200) to prevent enumeration
	}

	// 2. User not found or not active → silently return 200
	if user == nil || user.Status != model.UserStatusActive {
		return nil
	}

	// 3. Check for active token (deduplication — issued < 5 min ago)
	existingToken, err := s.authRepo.GetActivePasswordResetToken(s.db, user.UUID)
	if err != nil {
		s.log.Error("[AUTH-FORGOT-03] Failed to check existing reset token", "error", err)
		return nil
	}
	if existingToken != nil && time.Since(existingToken.CreatedAt) < 5*time.Minute {
		// Silently deduplicate — don't send another email
		return nil
	}

	// 4. Generate cryptographically secure reset token (32 bytes)
	rawToken, tokenHash, err := crypto.NewToken()
	if err != nil {
		s.log.Error("[AUTH-FORGOT-04] Failed to generate reset token", "error", err)
		return nil
	}

	// 5. Insert password_reset_tokens record
	resetToken := &model.PasswordResetToken{
		UserUUID:  user.UUID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		IPAddress: &ip,
	}
	if err := s.authRepo.CreatePasswordResetToken(s.db, resetToken); err != nil {
		s.log.Error("[AUTH-FORGOT-05] Failed to save reset token", "error", err)
		return nil
	}

	// 6. Send email (async)
	go func() {
		resetLink := fmt.Sprintf("%s/reset-password?token=%s", s.appURL, rawToken)
		body := mail.ResetPasswordBody(s.appName, lang, resetLink)
		subject := messages.Translate(lang, messages.EmailSubjectResetPassword)
		if err := mail.Send(user.Email, subject, body); err != nil {
			s.log.Error("[AUTH-FORGOT-06] Failed to send reset password email", "email", user.Email, "error", err)
		}
	}()

	// 7. TODO: Insert audit_logs (action: password_reset_requested, actor_id: user.UUID, ip)

	return nil
}

func (s *authService) CheckResetPasswordRateLimit(ctx context.Context, ip string) error {
	key := fmt.Sprintf("pwd_reset_verify:%s", ip)
	count, err := s.rdb.Incr(ctx, key).Result()
	if err != nil {
		s.log.Error("[AUTH-RESET-01] Redis failed to increment reset password rate limit", "error", err, "ip", ip)
		return err
	}
	if count == 1 {
		s.rdb.Expire(ctx, key, 1*time.Hour)
	}
	if count > 10 {
		return messages.ErrTooManyRequests
	}
	return nil
}

func (s *authService) ResetPassword(ctx context.Context, req request.ResetPasswordRequest, ip string) error {
	// 1. Hash the token from the URL to lookup in DB
	tokenHash := crypto.HashToken(req.Token)

	// 2. Lookup password_reset_tokens by token_hash
	resetToken, err := s.authRepo.GetPasswordResetTokenByHash(s.db, tokenHash)
	if err != nil {
		s.log.Error("[AUTH-RESET-02] Failed to lookup reset token", "error", err)
		return messages.ErrInternalServer
	}

	// 3. Token not found
	if resetToken == nil {
		return messages.ErrInvalidResetLink
	}

	// 4. Token expired
	if time.Now().After(resetToken.ExpiresAt) {
		return messages.ErrResetLinkExpired
	}

	// 5. Token already used
	if resetToken.UsedAt != nil {
		return messages.ErrResetLinkAlreadyUsed
	}

	// 6. Validate new password strength (score >= 3)
	if err := validate.Strong(req.NewPassword); err != nil {
		return messages.ErrPasswordTooWeak
	}

	// 7. Fetch user to compare passwords
	user, err := s.userRepo.GetByUUID(s.db, resetToken.UserUUID)
	if err != nil || user == nil {
		s.log.Error("[AUTH-RESET-03] Failed to fetch user for password reset", "error", err, "userUUID", resetToken.UserUUID)
		return messages.ErrInternalServer
	}

	// 8. Check new password != current password
	if user.Password != nil {
		match, err := s.hasher.Verify(req.NewPassword, *user.Password)
		if err != nil {
			s.log.Error("[AUTH-RESET-04] Failed to verify current password hash", "error", err)
			return messages.ErrInternalServer
		}
		if match {
			return messages.ErrPasswordSameAsCurrent
		}
	}

	// 9. Hash new password
	newHash, err := s.hasher.Hash(req.NewPassword)
	if err != nil {
		s.log.Error("[AUTH-RESET-05] Failed to hash new password", "error", err)
		return messages.ErrInternalServer
	}

	// 10. Transaction: update password, mark token used, revoke sessions + refresh tokens
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// a. Update user password
		user.Password = &newHash
		if err := s.userRepo.Update(tx, user); err != nil {
			return err
		}

		// b. Mark reset token as used
		now := time.Now()
		resetToken.UsedAt = &now
		if err := s.authRepo.UpdatePasswordResetToken(tx, resetToken); err != nil {
			return err
		}

		// c. Revoke all active sessions (reason: password_reset)
		reason := model.RevokeReason("password_reset")
		revokedSessionIDs, err := s.authRepo.RevokeSessionsByUserUUID(tx, user.UUID, reason)

		if err != nil {
			return err
		}

		// d. Revoke all refresh tokens for revoked sessions
		if err := s.authRepo.RevokeRefreshTokensBySessionIDs(tx, revokedSessionIDs); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		s.log.Error("[AUTH-RESET-06] Reset password transaction failed", "error", err, "userUUID", user.UUID)
		return messages.ErrInternalServer
	}

	// 11. TODO: Insert audit_logs (action: password_reset_completed, actor_id: user.UUID, ip)

	return nil
}

// checkLoginRateLimit increments the per-IP counter in Redis and rejects if limit exceeded.
func (s *authService) checkLoginRateLimit(ctx context.Context, ip string) error {
	key := fmt.Sprintf("login_attempts:%s", ip)

	count, err := s.rdb.Incr(ctx, key).Result()
	if err != nil {
		slog.Error("Login: Redis INCR failed", "ip", ip, "error", err)
		return nil // Fail open
	}

	if count == 1 {
		s.rdb.Expire(ctx, key, time.Duration(rateLimitWindowSecs)*time.Second)
	}

	if count > rateLimitMaxAttempts {
		slog.Warn("Login: rate limit exceeded", "ip", ip, "count", count)
		return messages.ErrRateLimitExceeded
	}

	return nil
}

// clearLoginRateLimit removes the rate-limit key for an IP after a successful login.
func (s *authService) clearLoginRateLimit(ctx context.Context, ip string) {
	key := fmt.Sprintf("login_attempts:%s", ip)
	s.rdb.Del(ctx, key)
}

// createOTPChallenge creates a new OTP challenge for the given user.
func (s *authService) createOTPChallenge(userUUID string, ip string) (*model.OTPChallenge, string, error) {
	raw, err := crypto.GenerateRandomBytes(4)
	if err != nil {
		return nil, "", err
	}
	code := fmt.Sprintf("%06d", int(raw[0])<<16|int(raw[1])<<8|int(raw[2])%1000000)
	code = code[:6]

	codeHash, err := s.hasher.Hash(code)
	if err != nil {
		return nil, "", err
	}

	otp := &model.OTPChallenge{
		UserUUID:  userUUID,
		CodeHash:  codeHash,
		Channel:   model.OTPChannelTOTP,
		ExpiresAt: time.Now().Add(5 * time.Minute),
		IPAddress: &ip,
		Attempts:  0,
	}

	if err := s.authRepo.CreateOTPChallenge(s.db, otp); err != nil {
		return nil, "", err
	}

	slog.Info("OTP challenge created", "user_uuid", userUUID, "challenge_id", otp.ID)

	return otp, code, nil
}

// logAttempt records a login attempt (fire-and-forget).
func (s *authService) logAttempt(identifier string, ip string, userAgent *string, success bool, reason *model.LoginFailureReason, userUUID *string) {
	la := &model.LoginAttempt{
		Identifier:    identifier,
		IPAddress:     ip,
		UserAgent:     userAgent,
		Success:       success,
		FailureReason: reason,
		UserUUID:      userUUID,
	}

	if err := s.authRepo.CreateLoginAttempt(s.db, la); err != nil {
		slog.Error("Login: failed to log attempt", "identifier", identifier, "error", err)
	}
}

func loginFailure(r model.LoginFailureReason) *model.LoginFailureReason {
	return &r
}

func (s *authService) RequestPasswordlessOTP(ctx context.Context, email string, lang string, ip string) (*response.OTPRequestResponse, error) {
	// 1. Rate-limit: max 3 OTP requests per email in 10 minutes
	rateLimitKey := fmt.Sprintf("otp_requests:%s", email)
	count, err := s.rdb.Incr(ctx, rateLimitKey).Result()
	if err != nil {
		slog.Error("RequestPasswordlessOTP: Redis INCR failed", "email", email, "error", err)
		// Fail open
	} else {
		if count == 1 {
			s.rdb.Expire(ctx, rateLimitKey, 10*time.Minute)
		}
		if count > 3 {
			return nil, messages.ErrRateLimitExceeded
		}
	}

	// 2. Look up user by email
	user, err := s.authRepo.GetUserByEmail(s.db, email)
	if err != nil {
		slog.Error("RequestPasswordlessOTP: failed to query user", "email", email, "error", err)
		return nil, messages.ErrInternalServer
	}
	if user == nil {
		// Silent 200 OK with dummy challenge to prevent user enumeration
		slog.Info("RequestPasswordlessOTP: user not found, returning dummy response", "email", email)
		return &response.OTPRequestResponse{
			ChallengeID: 0,
			ExpiresIn:   600,
		}, nil
	}

	// 3. Generate 6-digit OTP and hash it
	raw, err := crypto.GenerateRandomBytes(4)
	if err != nil {
		return nil, messages.ErrInternalServer
	}
	code := fmt.Sprintf("%06d", (int(raw[0])<<16|int(raw[1])<<8|int(raw[2]))%1000000)

	codeHash, err := s.hasher.Hash(code)
	if err != nil {
		return nil, messages.ErrInternalServer
	}

	// 4. Save OTP challenge
	otp := &model.OTPChallenge{
		UserUUID:  user.UUID,
		CodeHash:  codeHash,
		Channel:   model.OTPChannelEmail,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		IPAddress: &ip,
		Attempts:  0,
	}
	if err := s.authRepo.CreateOTPChallenge(s.db, otp); err != nil {
		slog.Error("RequestPasswordlessOTP: failed to create OTP challenge", "email", email, "error", err)
		return nil, messages.ErrInternalServer
	}

	// 5. Send OTP email asynchronously
	go func() {
		displayName := email
		if user.DisplayName != nil {
			displayName = *user.DisplayName
		}
		body := mail.OTPEmailBody(s.appName, lang, displayName, code)
		if err := mail.Send(email, messages.Translate(lang, messages.EmailSubjectOTP), body); err != nil {
			slog.Error("RequestPasswordlessOTP: failed to send OTP email", "email", email, "error", err)
		}
	}()

	slog.Info("RequestPasswordlessOTP: OTP challenge created", "email", email, "challenge_id", otp.ID, "code", code)

	return &response.OTPRequestResponse{
		ChallengeID: otp.ID,
		ExpiresIn:   600, // 10 minutes
	}, nil
}

func (s *authService) VerifyPasswordlessOTP(req request.MFAVerifyRequest, ip string, userAgent string) (*response.LoginResponse, error) {
	// 1. Fetch challenge
	challenge, err := s.authRepo.GetOTPChallengeByID(s.db, req.ChallengeID)
	if err != nil {
		slog.Error("VerifyPasswordlessOTP: failed to fetch challenge", "challenge_id", req.ChallengeID, "error", err)
		return nil, messages.ErrInternalServer
	}
	if challenge == nil {
		return nil, messages.ErrOTPExpired
	}

	// 2. Check expiry, max attempts, and used status
	if time.Now().After(challenge.ExpiresAt) || challenge.Attempts >= otpMaxAttempts || challenge.UsedAt != nil {
		if challenge.UsedAt == nil {
			_ = s.authRepo.MarkOTPUsed(s.db, challenge.ID)
		}
		return nil, messages.ErrOTPExpired
	}

	// 3. Verify OTP code
	match, err := s.hasher.Verify(req.OTPCode, challenge.CodeHash)
	if err != nil {
		slog.Error("VerifyPasswordlessOTP: OTP verification error", "challenge_id", req.ChallengeID, "error", err)
		return nil, messages.ErrInternalServer
	}
	if !match {
		_ = s.authRepo.IncrementOTPAttempts(s.db, challenge.ID)
		return nil, messages.ErrOTPInvalid
	}

	// 4. Mark OTP as used
	if err := s.authRepo.MarkOTPUsed(s.db, challenge.ID); err != nil {
		slog.Error("VerifyPasswordlessOTP: failed to mark OTP used", "challenge_id", req.ChallengeID, "error", err)
		return nil, messages.ErrInternalServer
	}

	// 5. Fetch user
	var user model.User
	if err := s.db.Preload("Organization").Where("uuid = ?", challenge.UserUUID).First(&user).Error; err != nil {
		slog.Error("VerifyPasswordlessOTP: failed to fetch user", "user_uuid", challenge.UserUUID, "error", err)
		return nil, messages.ErrInternalServer
	}

	// 6. Mark email as verified if not already
	if user.EmailVerifiedAt == nil {
		now := time.Now()
		user.EmailVerifiedAt = &now
		user.Status = model.UserStatusActive
		if err := s.userRepo.Update(s.db, &user); err != nil {
			slog.Error("VerifyPasswordlessOTP: failed to update email_verified_at", "user_uuid", user.UUID, "error", err)
			return nil, messages.ErrInternalServer
		}
	}

	// 7. Complete login (device, session, refresh token, JWT)
	loginReq := request.LoginRequest{
		Email:             user.Email,
		DeviceFingerprint: req.DeviceFingerprint,
		Platform:          req.Platform,
		DeviceName:        req.DeviceName,
	}

	return s.completeLogin(&user, loginReq, ip, userAgent)
}

func nilUint(v uint) *uint {
	if v == 0 {
		return nil
	}
	return &v
}

func (s *authService) getUserDTOWithPermissions(ctx context.Context, user *model.User) (*response.UserDTO, error) {
	dto := mapUserToDTO(user)

	var orgID uint
	if user.OrganizationID != nil {
		orgID = *user.OrganizationID
	}

	userRole, err := s.authRepo.GetActiveUserRole(s.db, user.UUID, orgID)
	if err == nil && userRole != nil {
		permRepo := repository.NewPermissionRepository(s.db)
		dto.Permissions = permRepo.LoadPermissionsFromDB(ctx, userRole.RoleID)
	}

	if dto.Permissions == nil {
		dto.Permissions = []string{}
	}

	return dto, nil
}

func (s *authService) GetProfile(ctx context.Context, userUUID string) (*response.UserDTO, error) {
	user, err := s.userRepo.GetByUUID(s.db, userUUID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, messages.ErrUserNotFound
	}
	return s.getUserDTOWithPermissions(ctx, user)
}

func (s *authService) UpdateProfile(ctx context.Context, userUUID string, req request.UpdateProfileRequest) (*response.UserDTO, error) {
	user, err := s.userRepo.GetByUUID(s.db, userUUID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, messages.ErrUserNotFound
	}

	if user.Email != req.Email {
		existing, err := s.userRepo.GetByEmail(s.db, req.Email)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, messages.ErrEmailAlreadyExists
		}
		user.Email = req.Email
	}

	user.DisplayName = &req.DisplayName

	if req.Password != nil && *req.Password != "" {
		passwordHash, err := s.hasher.Hash(*req.Password)
		if err != nil {
			slog.Error("UpdateProfile: failed to hash password", "error", err)
			return nil, err
		}
		user.Password = &passwordHash
	}

	if err := s.userRepo.Update(s.db, user); err != nil {
		return nil, err
	}

	return s.getUserDTOWithPermissions(ctx, user)
}

func mapUserToDTO(user *model.User) *response.UserDTO {
	if user == nil {
		return nil
	}
	return &response.UserDTO{
		ID:          user.ID,
		UUID:        user.UUID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
	}
}
