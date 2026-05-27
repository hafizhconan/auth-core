package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/visea-hive/auth-core/internal/request"
	"github.com/visea-hive/auth-core/internal/service"
	"github.com/visea-hive/auth-core/pkg/helpers"
	"github.com/visea-hive/auth-core/pkg/messages"
	"github.com/visea-hive/auth-core/pkg/validate"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))
	ip := c.ClientIP()

	// Rate Limiting Check (Fail fast before binding/validation)
	if err := h.authService.CheckRegistrationRateLimit(c.Request.Context(), ip); err != nil {
		if errors.Is(err, messages.ErrTooManyRequests) {
			c.JSON(http.StatusTooManyRequests, gin.H{"message": messages.Translate(lang, messages.ErrTooManyRequests)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		return
	}

	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrRegisterValidation), "errors": validationError.Errors})
		return
	}

	// Validate Password Strength
	if err := validate.Strong(req.Password); err != nil {
		validationError := helpers.ErrorResponse{
			Errors: []helpers.ValidationError{
				{FieldName: "password", RuleMessage: err.Error()},
			},
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrRegisterValidation), "errors": validationError.Errors})
		return
	}

	resp, err := h.authService.Register(c.Request.Context(), req, lang, ip)
	if err != nil {
		if errors.Is(err, messages.ErrEmailAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrEmailAlreadyExists)})
			return
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrRegisterValidation), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	var req request.VerifyEmailRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	ip := c.ClientIP()
	userAgent := c.Request.UserAgent()
	resp, err := h.authService.VerifyEmail(c.Request.Context(), req.Token, ip, userAgent)
	if err != nil {
		if errors.Is(err, messages.ErrInvalidVerificationLink) {
			c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrInvalidVerificationLink)})
			return
		}
		if errors.Is(err, messages.ErrVerificationLinkExpired) {
			c.JSON(http.StatusGone, gin.H{"message": messages.Translate(lang, messages.ErrVerificationLinkExpired)})
			return
		}
		if errors.Is(err, messages.ErrAlreadyVerified) {
			c.JSON(http.StatusOK, gin.H{"message": messages.Translate(lang, messages.ErrAlreadyVerified)})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrBadRequest), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	ip := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.authService.Login(req, lang, ip, userAgent)
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrRateLimitExceeded):
			c.JSON(http.StatusTooManyRequests, gin.H{"message": messages.Translate(lang, err)})
		case errors.Is(err, messages.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, err)})
		case errors.Is(err, messages.ErrAccountDisabled):
			c.JSON(http.StatusForbidden, gin.H{"message": messages.Translate(lang, err)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": messages.Translate(lang, messages.SuccessLogin, "User"), "data": resp})
}

func (h *AuthHandler) RequestOTP(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	var req request.OTPLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	ip := c.ClientIP()
	resp, err := h.authService.RequestPasswordlessOTP(c.Request.Context(), req.Email, lang, ip)
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrRateLimitExceeded):
			c.JSON(http.StatusTooManyRequests, gin.H{"message": messages.Translate(lang, err)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "OTP sent", "data": resp})
}

func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	var req request.MFAVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	ip := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.authService.VerifyPasswordlessOTP(req, ip, userAgent)
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrRateLimitExceeded):
			c.JSON(http.StatusTooManyRequests, gin.H{"message": messages.Translate(lang, err)})
		case errors.Is(err, messages.ErrOTPExpired):
			c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, err)})
		case errors.Is(err, messages.ErrOTPInvalid):
			c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, err)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": messages.Translate(lang, messages.SuccessLogin, "User"), "data": resp})
}

func (h *AuthHandler) VerifyMFA(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	var req request.MFAVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	ip := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.authService.VerifyMFA(req, ip, userAgent)
	if err != nil {
		switch {
		case errors.Is(err, messages.ErrOTPExpired):
			c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, err)})
		case errors.Is(err, messages.ErrOTPInvalid):
			c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, err)})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": messages.Translate(lang, messages.SuccessLogin, "User"), "data": resp})
}

func (h *AuthHandler) InviteUser(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	var req request.InviteUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	resp, err := h.authService.InviteUser(c.Request.Context(), req, lang)
	if err != nil {
		if errors.Is(err, messages.ErrUserAlreadyInOrganization) {
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrUserAlreadyInOrganization)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *AuthHandler) GetInviteDetails(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))
	token := c.Query("token")

	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrTokenInvalid)})
		return
	}

	resp, err := h.authService.GetInviteDetails(c.Request.Context(), token)
	if err != nil {
		if errors.Is(err, messages.ErrInviteExpiredOrInvalid) {
			c.JSON(http.StatusGone, gin.H{"message": messages.Translate(lang, messages.ErrInviteExpiredOrInvalid)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) RegisterInvited(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))
	ip := c.ClientIP()
	userAgent := c.Request.UserAgent()

	var req request.AcceptInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrAcceptInviteValidation), "errors": validationError.Errors})
		return
	}

	// Validate Password Strength
	if err := validate.Strong(req.Password); err != nil {
		validationError := helpers.ErrorResponse{
			Errors: []helpers.ValidationError{
				{FieldName: "password", RuleMessage: err.Error()},
			},
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrAcceptInviteValidation), "errors": validationError.Errors})
		return
	}

	resp, err := h.authService.RegisterInvited(c.Request.Context(), req, ip, userAgent)
	if err != nil {
		if errors.Is(err, messages.ErrInviteExpiredOrInvalid) {
			c.JSON(http.StatusGone, gin.H{"message": messages.Translate(lang, messages.ErrInviteExpiredOrInvalid)})
			return
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrAcceptInviteValidation), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))
	ip := c.ClientIP()

	var req request.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	resp, err := h.authService.Refresh(c.Request.Context(), req, lang, ip)
	if err != nil {
		if errors.Is(err, messages.ErrRefreshTokenInvalid) || errors.Is(err, messages.ErrRefreshTokenRevoked) || errors.Is(err, messages.ErrRefreshTokenExpired) {
			c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, err)})
			return
		}
		if errors.Is(err, messages.ErrUnauthorized) {
			c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer), "errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))
	ip := c.ClientIP()

	// Rate Limiting Check (Fail fast before binding/validation)
	if err := h.authService.CheckForgotPasswordRateLimit(c.Request.Context(), ip); err != nil {
		if errors.Is(err, messages.ErrTooManyRequests) {
			c.JSON(http.StatusTooManyRequests, gin.H{"message": messages.Translate(lang, messages.ErrTooManyRequests)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		return
	}

	var req request.ForgotPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	_ = h.authService.ForgotPassword(c.Request.Context(), req, lang, ip)

	// Always respond 200 regardless of result (prevent enumeration)
	c.JSON(http.StatusOK, gin.H{"message": messages.Translate(lang, messages.SuccessForgotPassword)})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))
	ip := c.ClientIP()

	// Rate Limiting Check (Fail fast before binding/validation)
	if err := h.authService.CheckResetPasswordRateLimit(c.Request.Context(), ip); err != nil {
		if errors.Is(err, messages.ErrTooManyRequests) {
			c.JSON(http.StatusTooManyRequests, gin.H{"message": messages.Translate(lang, messages.ErrTooManyRequests)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		return
	}

	var req request.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrGeneralInvalidInput), "errors": validationError.Errors})
		return
	}

	// Validate Password Strength
	if err := validate.Strong(req.NewPassword); err != nil {
		validationError := helpers.ErrorResponse{
			Errors: []helpers.ValidationError{
				{FieldName: "new_password", RuleMessage: err.Error()},
			},
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrPasswordTooWeak), "errors": validationError.Errors})
		return
	}

	err := h.authService.ResetPassword(c.Request.Context(), req, ip)
	if err != nil {
		if errors.Is(err, messages.ErrInvalidResetLink) {
			c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrInvalidResetLink)})
			return
		}
		if errors.Is(err, messages.ErrResetLinkExpired) {
			c.JSON(http.StatusGone, gin.H{"message": messages.Translate(lang, messages.ErrResetLinkExpired)})
			return
		}
		if errors.Is(err, messages.ErrResetLinkAlreadyUsed) {
			c.JSON(http.StatusBadRequest, gin.H{"message": messages.Translate(lang, messages.ErrResetLinkAlreadyUsed)})
			return
		}
		if errors.Is(err, messages.ErrPasswordTooWeak) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrPasswordTooWeak)})
			return
		}
		if errors.Is(err, messages.ErrPasswordSameAsCurrent) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"message": messages.Translate(lang, messages.ErrPasswordSameAsCurrent)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": messages.Translate(lang, messages.SuccessResetPassword)})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	user, err := h.authService.GetProfile(c.Request.Context(), userInfo.UserUUID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": messages.Translate(lang, messages.ErrUserNotFound)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": messages.Translate(lang, messages.SuccessGet, "profile"),
		"data":    user,
	})
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	lang := messages.ParseLang(c.GetHeader("Accept-Language"))

	userInfo := helpers.GetUserInformation(c)
	if userInfo == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": messages.Translate(lang, messages.ErrUnauthorized)})
		return
	}

	var req request.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validationError := helpers.GenerateErrorValidationResponse(err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": messages.Translate(lang, messages.ErrGeneralInvalidInput),
			"errors":  validationError.Errors,
		})
		return
	}

	// Validate Password Strength if provided
	if req.Password != nil && *req.Password != "" {
		if err := validate.Strong(*req.Password); err != nil {
			validationError := helpers.ErrorResponse{
				Errors: []helpers.ValidationError{
					{FieldName: "password", RuleMessage: err.Error()},
				},
			}
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": messages.Translate(lang, messages.ErrGeneralInvalidInput),
				"errors":  validationError.Errors,
			})
			return
		}
	}

	user, err := h.authService.UpdateProfile(c.Request.Context(), userInfo.UserUUID, req)
	if err != nil {
		if errors.Is(err, messages.ErrEmailAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"message": messages.Translate(lang, messages.ErrEmailAlreadyExists)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": messages.Translate(lang, messages.ErrInternalServer)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": messages.Translate(lang, messages.SuccessUpdate, "profile"),
		"data":    user,
	})
}
