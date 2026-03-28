package middleware

import (
	"context"

	"github.com/google/uuid"

	"go-boilerplate/internal/iam/auth"
)

type ctxKey int

const (
	accessClaimsKey ctxKey = iota
)

// WithAccessClaims stores parsed access claims in the request context.
func WithAccessClaims(ctx context.Context, c *auth.AccessClaims) context.Context {
	return context.WithValue(ctx, accessClaimsKey, c)
}

// AccessClaims returns access JWT claims if present.
func AccessClaims(ctx context.Context) (*auth.AccessClaims, bool) {
	v, ok := ctx.Value(accessClaimsKey).(*auth.AccessClaims)
	return v, ok && v != nil
}

// UserID returns the subject user id from claims.
func UserID(ctx context.Context) (uuid.UUID, bool) {
	c, ok := AccessClaims(ctx)
	if !ok || c.Subject == "" {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}
