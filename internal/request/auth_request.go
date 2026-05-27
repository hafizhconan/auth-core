package request

// RegisterRequest represents the payload for user registration.
type RegisterRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	DisplayName string `json:"display_name" binding:"required,min=2"`
}

// VerifyEmailRequest represents the payload for email verification.
type VerifyEmailRequest struct {
	Token string `form:"token" binding:"required"`
}

// ForgotPasswordRequest represents the payload for forgot password.
type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ResetPasswordRequest represents the payload for resetting password.
type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// LoginRequest represents the input payload for email/password login.
type LoginRequest struct {
	Email             string `json:"email" binding:"required,email"`
	Password          string `json:"password" binding:"required"`
	DeviceFingerprint string `json:"device_fingerprint" binding:"required"`
	Platform          string `json:"platform" binding:"required,oneof=ios android web"`
	DeviceName        string `json:"device_name"`
}

// MFAVerifyRequest represents the input payload for MFA OTP verification.
type MFAVerifyRequest struct {
	ChallengeID       uint   `json:"challenge_id" binding:"required"`
	OTPCode           string `json:"otp_code" binding:"required"`
	DeviceFingerprint string `json:"device_fingerprint" binding:"required"`
	Platform          string `json:"platform" binding:"required,oneof=ios android web"`
	DeviceName        string `json:"device_name"`
}

// InviteUserRequest represents the payload for an admin to invite a new user.
type InviteUserRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// AcceptInviteRequest represents the payload for accepting an invitation.
type AcceptInviteRequest struct {
	Token       string `json:"token" binding:"required"`
	Password    string `json:"password" binding:"required,min=8"`
	DisplayName string `json:"display_name" binding:"required,min=2"`
}

// RefreshTokenRequest represents the payload for rotating a refresh token.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// OTPLoginRequest represents the payload for requesting a passwordless OTP.
type OTPLoginRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// UpdateProfileRequest represents the payload for updating a user profile.
type UpdateProfileRequest struct {
	DisplayName string  `json:"display_name" binding:"required,min=2"`
	Email       string  `json:"email" binding:"required,email"`
	Password    *string `json:"password,omitempty" binding:"omitempty,min=8"`
}
