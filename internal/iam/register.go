package iam

import (
	"net/http"

	"go-boilerplate/internal/iam/auth"
	"go-boilerplate/internal/iam/permission"
	"go-boilerplate/internal/iam/role"
	"go-boilerplate/internal/iam/user"
	"go-boilerplate/internal/shared/httpserver"
	"go-boilerplate/internal/shared/middleware"
)

// RegisterRoutes mounts auth, users, roles, and permissions under /api/v1.
func RegisterRoutes(mux *http.ServeMux, deps httpserver.Dependencies) {
	registerAuthRoutes(mux, deps)
	registerUserRoutes(mux, deps)
	registerRoleRoutes(mux, deps)
	registerPermissionRoutes(mux, deps)
}

func registerAuthRoutes(mux *http.ServeMux, deps httpserver.Dependencies) {
	svc := auth.NewService(deps.DB, deps.Config)
	h := auth.NewHandler(svc)
	mux.HandleFunc("POST /api/v1/auth/signup", h.Signup)
	mux.HandleFunc("POST /api/v1/auth/signin", h.Signin)
	mux.HandleFunc("POST /api/v1/auth/refresh", h.Refresh)
}

func registerUserRoutes(mux *http.ServeMux, deps httpserver.Dependencies) {
	svc := user.NewService(deps.DB)
	h := user.NewHandler(svc)
	cfg := deps.Config

	mux.Handle("GET /api/v1/users", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("users:read"),
	)(http.HandlerFunc(h.List)))

	mux.Handle("GET /api/v1/users/{id}", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("users:read"),
	)(http.HandlerFunc(h.GetByID)))

	mux.Handle("GET /api/v1/users/me", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("users:read-me"),
	)(http.HandlerFunc(h.Me)))

	mux.Handle("PUT /api/v1/users/{id}/permissions", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("users:update"),
	)(http.HandlerFunc(h.SetPermissions)))
}

func registerRoleRoutes(mux *http.ServeMux, deps httpserver.Dependencies) {
	svc := role.NewService(deps.DB)
	h := role.NewHandler(svc)
	cfg := deps.Config

	mux.Handle("POST /api/v1/roles", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("roles:create"),
	)(http.HandlerFunc(h.Create)))

	mux.Handle("PUT /api/v1/roles/{id}", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("roles:update"),
	)(http.HandlerFunc(h.Update)))

	mux.Handle("GET /api/v1/roles", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("roles:read"),
	)(http.HandlerFunc(h.List)))

	mux.Handle("GET /api/v1/roles/{id}", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("roles:read"),
	)(http.HandlerFunc(h.GetByID)))

	mux.Handle("DELETE /api/v1/roles/{id}", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("roles:delete"),
	)(http.HandlerFunc(h.Delete)))
}

func registerPermissionRoutes(mux *http.ServeMux, deps httpserver.Dependencies) {
	svc := permission.NewService(deps.DB)
	h := permission.NewHandler(svc)
	cfg := deps.Config

	mux.Handle("GET /api/v1/permissions", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("permissions:read"),
	)(http.HandlerFunc(h.List)))
}
