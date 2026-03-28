package router

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	"go-boilerplate/internal/iam"
	"go-boilerplate/internal/shared/httpserver"
	"go-boilerplate/internal/shared/middleware"
	"go-boilerplate/internal/todo"
)

// New builds the application HTTP handler: IAM feature (auth, users, roles, permissions) + todo.
// Swagger UI: GET /swagger/index.html
func New(deps httpserver.Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	iam.RegisterRoutes(mux, deps)
	todo.RegisterRoutes(mux, deps)
	return middleware.RequestLog(deps.Config)(mux)
}
