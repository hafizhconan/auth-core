package response

// LoginResponse is the payload returned on a successful login.
type LoginResponse struct {
	AccessToken  string   `json:"access_token,omitempty"`
	RefreshToken string   `json:"refresh_token,omitempty"`
	ExpiresIn    int      `json:"expires_in,omitempty"` // seconds
	MFARequired  bool     `json:"mfa_required"`
	ChallengeID  *uint    `json:"challenge_id,omitempty"`
	User         *UserDTO `json:"user,omitempty"`
}

// UserDTO is a minimal user representation returned inside LoginResponse.
type UserDTO struct {
	ID          uint     `json:"id"`
	UUID        string   `json:"uuid"`
	Email       string   `json:"email"`
	DisplayName *string  `json:"display_name"`
	AvatarURL   *string  `json:"avatar_url"`
	Permissions []string `json:"permissions"`
}

// TokenResponse represents the JWT access and refresh tokens.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"` // Access token TTL in seconds
}

// RegisterResponse represents the response after successful registration.
type RegisterResponse struct {
	UserUUID string `json:"user_uuid"`
	Message  string `json:"message"`
}

// OTPRequestResponse represents the response after requesting a passwordless OTP.
type OTPRequestResponse struct {
	ChallengeID uint `json:"challenge_id"`
	ExpiresIn   int  `json:"expires_in"` // seconds until OTP expires
}

// InviteDetailsResponse represents the response for fetching invite details.
type InviteDetailsResponse struct {
	Email               string `json:"email"`
	RequiresPasswordSet bool   `json:"requires_password_set"`
}

// InviteUserResponse represents the response after successfully inviting a user.
type InviteUserResponse struct {
	UserUUID string `json:"user_id"`
	Status   string `json:"status"`
}
