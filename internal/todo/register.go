package todo

import (
	"net/http"

	"go-boilerplate/internal/shared/httpserver"
	"go-boilerplate/internal/shared/middleware"
)

// RegisterRoutes mounts todo CRUD under /api/v1/todos.
func RegisterRoutes(mux *http.ServeMux, deps httpserver.Dependencies) {
	svc := NewService(deps.DB)
	h := NewHandler(svc)
	cfg := deps.Config

	mux.Handle("POST /api/v1/todos", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("todo:create"),
	)(http.HandlerFunc(h.Create)))

	mux.Handle("GET /api/v1/todos", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("todo:read"),
	)(http.HandlerFunc(h.List)))

	mux.Handle("GET /api/v1/todos/{id}", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("todo:read"),
	)(http.HandlerFunc(h.GetByID)))

	mux.Handle("PUT /api/v1/todos/{id}", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("todo:update"),
	)(http.HandlerFunc(h.Update)))

	mux.Handle("DELETE /api/v1/todos/{id}", middleware.Chain(
		middleware.Auth(cfg),
		middleware.RequirePermission("todo:delete"),
	)(http.HandlerFunc(h.Delete)))
}
