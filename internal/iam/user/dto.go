package user

import "time"

// SetPermissionsRequest replaces direct user permissions (not role-based).
type SetPermissionsRequest struct {
	PermissionCodes []string `json:"permission_codes" validate:"dive,required"`
}

// Response is a public user representation.
type Response struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
