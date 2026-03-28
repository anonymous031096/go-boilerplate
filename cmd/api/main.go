// @title Go Boilerplate API
// @version 1.0
// @description REST API: IAM (auth, users, roles, permissions) và todos. Dùng Bearer JWT (access) cho các endpoint bảo vệ. Mọi response JSON đều có dạng {"success":bool,"data":any,"message":string}.
// @termsOfService https://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT access token, prefix Bearer và một khoảng trắng rồi tới token.

package main

import (
	"context"
	"database/sql"
	"go-boilerplate/internal/config"
	"go-boilerplate/internal/router"
	"go-boilerplate/internal/shared/httpserver"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "go-boilerplate/docs" // swagger: đăng ký doc.json cho UI

	_ "github.com/lib/pq" // Driver cho Postgres
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	handler := router.New(httpserver.Dependencies{DB: db, Config: cfg})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("Server listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
	log.Println("Server stopped")
}
