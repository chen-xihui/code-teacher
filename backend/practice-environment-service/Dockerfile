# 使用官方Go镜像作为构建环境
FROM golang:1.24-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制go.mod和go.sum文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用程序
RUN go build -o practice-environment-service main.go

# 使用轻量级的Alpine镜像作为运行环境
FROM alpine:latest

# 设置工作目录
WORKDIR /app

# 复制构建好的二进制文件
COPY --from=builder /app/practice-environment-service .

# 复制环境变量示例文件
COPY .env.example .env

# 暴露端口
EXPOSE 8081

# 运行应用程序
CMD ["./practice-environment-service"]
