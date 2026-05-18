.PHONY: build run test clean docker-build docker-up docker-down

# 项目变量
APP_NAME=wedding-server
BUILD_DIR=bin
MAIN_FILE=cmd/server/main.go

# 构建
build:
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_FILE)

# 运行
run: build
	$(BUILD_DIR)/$(APP_NAME) -config configs/config.yaml

# 开发模式 (热重载, 需要 air)
dev:
	air -c .air.toml

# 运行测试
test:
	go test -v -cover ./...

# 代码检查
lint:
	golangci-lint run ./...

# 清理
clean:
	rm -rf $(BUILD_DIR)
	go clean

# 生成 Swagger 文档
swagger:
	swag init -g cmd/server/main.go -o docs

# Docker 构建
docker-build:
	docker build -t $(APP_NAME):latest .

# Docker 启动
docker-up:
	docker-compose -f deployments/docker-compose.yml up -d

# Docker 停止
docker-down:
	docker-compose -f deployments/docker-compose.yml down

# Docker 日志
docker-logs:
	docker-compose -f deployments/docker-compose.yml logs -f

# 数据库迁移
migrate-init:
	mysql -u root -p < scripts/init.sql

# 依赖管理
tidy:
	go mod tidy
	go mod verify
