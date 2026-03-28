include .env
export $(shell sed 's/=.*//' .env)

# Biến cấu hình
MAIN_PATH=cmd/api/main.go
BINARY_NAME=go-boilerplate

# --- Database Migrations ---
migrate-up:
	migrate -path migrations/ -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable" up

migrate-down:
	migrate -path migrations/ -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable" down

# --- App Commands ---
run:
	go run $(MAIN_PATH)

build:
	go build -o bin/$(BINARY_NAME) $(MAIN_PATH)

tidy:
	go mod tidy

## swagger: Tạo lại docs/swagger.json từ chú thích trong code (cần sau khi đổi API)
## -g main.go tương đối cmd/api; -d liệt kê package có .go (tránh thư mục internal/shared không có file .go ở root)
SWAG_DIRS := ./cmd/api,./internal/iam,./internal/todo,./internal/router,./internal/shared/httpx,./internal/shared/middleware,./internal/shared/httpserver,./internal/config
swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.16.4 init -g main.go -o docs -d $(SWAG_DIRS) --parseInternal --parseDependency

## watch: Chạy air để tự động reload khi sửa code
watch:
	air

.PHONY: migrate-up migrate-down run build tidy watch swagger