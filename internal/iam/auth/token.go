package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const tokenUseAccess = "access"
const tokenUseRefresh = "refresh"

// RoleClaim describes a role and permission codes attached to that role in the access token.
type RoleClaim struct {
	Code        string   `json:"code"`
	Permissions []string `json:"permissions"`
}

// AccessClaims is the JWT payload for access tokens.
type AccessClaims struct {
	jwt.RegisteredClaims
	TokenUse          string      `json:"token_use"`
	Email             string      `json:"email,omitempty"`
	Roles             []RoleClaim `json:"roles"`
	DirectPermissions []string    `json:"direct_permissions"`
}

// RefreshClaims is the JWT payload for refresh tokens.
type RefreshClaims struct {
	jwt.RegisteredClaims
	TokenUse string `json:"token_use"`
}

// SignAccessToken builds a signed access JWT.
func SignAccessToken(secret string, userID uuid.UUID, email string, roles []RoleClaim, direct []string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := AccessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
		TokenUse:          tokenUseAccess,
		Email:             email,
		Roles:             roles,
		DirectPermissions: direct,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)
	return t.SignedString([]byte(secret))
}

// SignRefreshToken builds a signed refresh JWT.
func SignRefreshToken(secret string, userID uuid.UUID, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := RefreshClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
		TokenUse: tokenUseRefresh,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)
	return t.SignedString([]byte(secret))
}

// ParseAccessToken validates an access token and returns claims.
func ParseAccessToken(tokenString, secret string) (*AccessClaims, error) {
	var claims AccessClaims
	_, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims.TokenUse != tokenUseAccess {
		return nil, errors.New("invalid token use")
	}
	return &claims, nil
}

// ParseRefreshToken validates a refresh token and returns claims.
func ParseRefreshToken(tokenString, secret string) (*RefreshClaims, error) {
	var claims RefreshClaims
	_, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims.TokenUse != tokenUseRefresh {
		return nil, errors.New("invalid token use")
	}
	return &claims, nil
}

// HasPermission returns true if code is granted via any role or direct_permissions.
func (c *AccessClaims) HasPermission(code string) bool {
	for _, d := range c.DirectPermissions {
		if d == code {
			return true
		}
	}
	for _, r := range c.Roles {
		for _, p := range r.Permissions {
			if p == code {
				return true
			}
		}
	}
	return false
}
