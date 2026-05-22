FROM golang:1.21-alpine AS builder

WORKDIR /app

# 依赖缓存
COPY go.mod go.sum ./
RUN go mod download

# 复制源码
COPY . .

# 构建
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/wedding-server ./cmd/server/main.go

# 运行阶段
FROM alpine:3.18

WORKDIR /app

# 时区设置
RUN apk add --no-cache tzdata ca-certificates
ENV TZ=Asia/Shanghai

# 复制构建产物和配置
COPY --from=builder /app/bin/wedding-server .
COPY --from=builder /app/configs/config.yaml ./configs/
COPY --from=builder /app/scripts/init.sql ./scripts/

EXPOSE 8080

CMD ["./wedding-server", "-config", "configs/config.yaml"]
