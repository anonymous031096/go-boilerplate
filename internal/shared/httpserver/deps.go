package httpserver

import (
	"database/sql"

	"go-boilerplate/internal/config"
)

// Dependencies is shared wiring for HTTP handlers (DB + app config).
type Dependencies struct {
	DB     *sql.DB
	Config *config.Config
}
