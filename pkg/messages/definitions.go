package messages

// --- Success Messages ---

// Use these predefined success types for standard operations
var (
	SuccessCreate = newSuccess("create", "%s berhasil disimpan", "%s successfully saved")
	SuccessUpdate = newSuccess("update", "%s berhasil diperbarui", "%s successfully updated")
	SuccessDelete = newSuccess("delete", "%s berhasil dihapus", "%s successfully deleted")
	SuccessGet    = newSuccess("get", "%s berhasil diambil", "%s successfully retrieved")

	// Custom Auth Success & Subjects
	SuccessRegister           = newSuccess("register", "Silakan periksa kotak masuk untuk memverifikasi email", "Please check your inbox to verify your email")
	EmailSubjectVerify        = newSuccess("verify_subject", "Verifikasi Email Anda", "Verify Your Email")
	EmailSubjectOTP           = newSuccess("otp_subject", "Kode Verifikasi OTP", "OTP Verification Code")
	SuccessForgotPassword     = newSuccess("forgot_password", "Silahkan periksa kotak masuk untuk mereset password akun", "Please check your inbox to reset your account password")
	EmailSubjectResetPassword = newSuccess("reset_password_subject", "Reset Password Akun Anda", "Reset Your Account Password")
	SuccessResetPassword      = newSuccess("reset_password", "Password berhasil direset", "Password has been reset successfully")
	EmailSubjectInvite        = newSuccess("invite_subject", "Undangan Bergabung", "Invitation to Join")
	EmailSubjectSecurityAlert = newSuccess("security_alert_subject", "Peringatan Keamanan - Aktivitas Mencurigakan Terdeteksi", "Security Alert - Suspicious Activity Detected")
)

var (
	// Auth Success
	SuccessLogin      = newSuccess("login", "%s berhasil login", "%s successfully logged in")
	SuccessAssignRole = newSuccess("assign_role", "Role berhasil ditetapkan ke user", "Role successfully assigned to user")
)

// --- Error Definitions ---
// Use these as standard error variables that can be checked with errors.Is()
var (
	// General API Errors
	ErrInternalServer      = NewError("terjadi kesalahan pada server", "Internal server error occurred")
	ErrBadRequest          = NewError("permintaan tidak valid", "Invalid request")
	ErrGeneralInvalidInput = NewError("input tidak valid", "Invalid input")
	ErrUnauthorized        = NewError("tidak ada akses (unauthorized)", "Unauthorized access")
	ErrForbidden           = NewError("akses ditolak (forbidden)", "Access forbidden")
)

var (
	// Organization Errors
	ErrOrganizationNotFound   = NewError("organization tidak ditemukan", "Organization not found")
	ErrOrganizationNameExists = NewError("nama organization sudah digunakan", "Organization name already exists")

	// Role Errors
	ErrRoleNameTaken = NewError("nama role sudah digunakan di organisasi ini", "Role name already taken in this organization")
	ErrRoleNotFound  = NewError("role tidak ditemukan", "Role not found")
	ErrRoleIsSystem  = NewError("role sistem tidak dapat dimodifikasi", "System roles cannot be modified")

	// User Role Errors
	ErrUserNotFound            = NewError("user tidak ditemukan atau tidak aktif", "User not found or inactive")
	ErrRoleOrgMismatch         = NewError("role tidak termasuk dalam organisasi ini", "Role does not belong to this organization")
	ErrUserRoleAlreadyAssigned = NewError("role sudah ditetapkan ke user di organisasi ini", "Role already assigned to user in this organization")
	ErrUserRoleNotFound        = NewError("penugasan role tidak ditemukan atau sudah dicabut", "Role assignment not found or already revoked")

	// Role & Permission Errors
	ErrPermissionNotFound          = NewError("permission tidak ditemukan", "Permission not found")
	ErrPermissionDeprecated        = NewError("tidak dapat menetapkan permission yang sudah deprecated", "Cannot assign a deprecated permission")
	ErrPermissionAlreadyAssigned   = NewError("permission sudah ditetapkan ke role ini", "Permission already assigned to role")
	ErrRolePermissionNotFound      = NewError("permission tidak ditetapkan ke role ini", "Permission not assigned to role")
	ErrPermissionAlreadyDeprecated = NewError("permission sudah di-deprecate", "Permission already deprecated")
	ErrPermissionKeyExists         = NewError("permission key sudah digunakan", "Permission key already exists")

	// Service Errors
	ErrServiceSlugExists    = NewError("slug service sudah digunakan", "Service slug already exists")
	ErrServiceSuspended     = NewError("service sudah disuspend", "Service already suspended")
	ErrServiceAlreadyActive = NewError("service sudah aktif", "Service already active")
	ErrServiceNotFound      = NewError("service tidak ditemukan", "Service not found")

	// Standard CRUD Errors
	ErrGeneralCreated         = NewError("data gagal dibuat", "Failed to create data")
	ErrGeneralUpdated         = NewError("data gagal diperbarui", "Failed to update data")
	ErrGeneralDeleted         = NewError("data gagal dihapus", "Failed to delete data")
	ErrGeneralNotFound        = NewError("data tidak ditemukan", "Data not found")
	ErrGeneralNotFoundPartial = NewError("sebagian data tidak ditemukan", "Some data not found")
	ErrGeneralID              = NewError("id tidak valid", "Invalid ID")
)

var (
	// Datatable Errors
	ErrSortColumn = NewError("kolom pengurutan tidak valid", "Invalid sort column")
	ErrSortOrder  = NewError("urutan pengurutan tidak valid", "Invalid sort order")
)

var (
	// JWT / Auth Token Errors
	ErrTokenInvalid          = NewError("token tidak valid", "Token is invalid")
	ErrTokenExpired          = NewError("token sudah kadaluarsa", "Token has expired")
	ErrTokenUnexpectedMethod = NewError("metode penandatanganan token tidak didukung", "Unexpected token signing method")
)

var (
	// Crypto / Hashing Errors
	ErrHashInvalidFormat       = NewError("format hash tidak valid", "Encoded hash is not in the correct format")
	ErrHashIncompatibleVersion = NewError("versi argon2 tidak kompatibel", "Incompatible argon2 version")
)

var (
	// Password Validation Errors
	ErrPasswordTooWeak        = NewError("password terlalu lemah", "Password is too weak")
	ErrRegisterValidation     = NewError("password lemah atau email tidak valid", "weak password or invalid email")
	ErrAcceptInviteValidation = NewError("password lemah atau token tidak valid", "weak password or invalid token")
)

var (
	// Auth Errors
	ErrInvalidCredentials        = NewError("email atau password salah", "Invalid credentials")
	ErrAccountDisabled           = NewError("akun dinonaktifkan", "Account is disabled")
	ErrRateLimitExceeded         = NewError("terlalu banyak percobaan, coba lagi nanti", "Too many attempts, please try again later")
	ErrMFARequired               = NewError("verifikasi MFA diperlukan", "MFA verification required")
	ErrOTPInvalid                = NewError("kode OTP tidak valid", "Invalid OTP code")
	ErrOTPExpired                = NewError("kode OTP sudah kadaluarsa atau terkunci", "OTP challenge expired or locked")
	ErrNoRoleAssigned            = NewError("tidak ada role yang ditetapkan", "No role assigned to this user")
	ErrEmailAlreadyExists        = NewError("email sudah digunakan", "Email already in use")
	ErrTooManyRequests           = NewError("terlalu banyak permintaan", "Too many requests. Please try again later.")
	ErrInvalidVerificationLink   = NewError("link verifikasi tidak valid atau tidak ditemukan", "Invalid verification link")
	ErrVerificationLinkExpired   = NewError("link verifikasi sudah kadaluarsa", "Verification link has expired")
	ErrAlreadyVerified           = NewError("email sudah diverifikasi", "Email is already verified")
	ErrUserAlreadyInOrganization = NewError("user sudah terdaftar", "User already registered")
	ErrInviteExpiredOrInvalid    = NewError("undangan kadaluarsa atau tidak valid", "Invite expired or invalid")

	// Refresh Token Specific
	ErrRefreshTokenInvalid            = NewError("refresh token tidak valid", "Invalid refresh token")
	ErrRefreshTokenRevoked            = NewError("refresh token sudah dicabut", "Token revoked")
	ErrRefreshTokenExpired            = NewError("refresh token sudah kadaluarsa", "Refresh token expired")
	ErrRefreshTokenSuspiciousDetected = NewError("refresh token terdeteksi mencurigakan", "Refresh token detected as suspicious")

	// Forgot & Reset Password
	ErrInvalidResetLink      = NewError("link reset tidak valid atau sudah digunakan", "Invalid or already used reset link")
	ErrResetLinkExpired      = NewError("link reset sudah kadaluarsa", "Reset link has expired")
	ErrResetLinkAlreadyUsed  = NewError("link reset sudah digunakan", "Reset link has already been used")
	ErrPasswordSameAsCurrent = NewError("password baru tidak boleh sama dengan password saat ini", "New password must differ from current password")
)
