package role

// Request is used for create/update with permission codes.
type Request struct {
	Code            string   `json:"code" validate:"required,min=2,max=64"`
	Name            string   `json:"name" validate:"required,min=2,max=128"`
	PermissionCodes []string `json:"permission_codes" validate:"dive,required"`
}

// Response is a role with permission codes.
type Response struct {
	ID              string   `json:"id"`
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	PermissionCodes []string `json:"permission_codes"`
}
