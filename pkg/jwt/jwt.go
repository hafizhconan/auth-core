package jwt

import (
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/visea-hive/auth-core/pkg/messages"
)

// Claims is the full set of JWT claims for an access token.
// Standard fields (iss, sub, exp, iat) are embedded via RegisteredClaims
type Claims struct {
	jwt.RegisteredClaims

	// User identity
	UserUUID       string  `json:"user_uuid"`
	Name           string  `json:"name"`
	Email          string  `json:"email"`
	AvatarURL      *string `json:"avatar_url"`
	SessionID      string  `json:"sid"`
	ActiveOrgID    uint    `json:"active_org_id"`
	ActiveOrgName  string  `json:"active_org_name"`
	ActiveRoleID   uint    `json:"active_role_id"`
	ActiveRoleName string  `json:"active_role_name"`
}

// Manager mints and verifies JWT access tokens.
type Manager struct {
	secret     []byte
	privateKey *rsa.PrivateKey
	ttl        time.Duration
}

// New creates a Manager with the given HMAC secret and token TTL.
// It also checks if a base64 PEM RS256 JWT_PRIVATE_KEY is available in the environment.
func New(secret string, ttl time.Duration) *Manager {
	manager := &Manager{
		secret: []byte(secret),
		ttl:    ttl,
	}

	privB64 := os.Getenv("JWT_PRIVATE_KEY")
	if privB64 != "" {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privB64))
		if err == nil {
			priv, err := jwt.ParseRSAPrivateKeyFromPEM(raw)
			if err == nil {
				manager.privateKey = priv
			} else {
				fmt.Printf("jwt: failed to parse RSA private key PEM: %v\n", err)
			}
		} else {
			fmt.Printf("jwt: failed to base64-decode JWT_PRIVATE_KEY: %v\n", err)
		}
	}

	return manager
}

// Sign mints a signed access token from the given claims.
// It uses RS256 if a private key is loaded, falling back to HS256 if not.
func (m *Manager) Sign(claims Claims) (string, error) {
	now := time.Now()
	claims.IssuedAt = jwt.NewNumericDate(now)
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(m.ttl))

	if m.privateKey != nil {
		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		signed, err := token.SignedString(m.privateKey)
		if err != nil {
			return "", fmt.Errorf("jwt: failed to sign token using RS256: %w", err)
		}
		return signed, nil
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("jwt: failed to sign token using HS256: %w", err)
	}
	return signed, nil
}

// Verify parses and validates a token string, returning the embedded Claims.
// Returns messages.ErrTokenExpired or messages.ErrTokenInvalid on failure.
func (m *Manager) Verify(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if m.privateKey != nil {
			if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, messages.ErrTokenUnexpectedMethod
			}
			return &m.privateKey.PublicKey, nil
		}

		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, messages.ErrTokenUnexpectedMethod
		}
		return m.secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, messages.ErrTokenExpired
		}
		return nil, messages.ErrTokenInvalid
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, messages.ErrTokenInvalid
	}

	return claims, nil
}
