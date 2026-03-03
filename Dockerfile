# 阶段 1: 编译
FROM golang:1.25.5-alpine AS builder
# 设置工作目录
WORKDIR /app
# 设置代理加速下载（国内环境建议加上）
ENV GOPROXY=https://goproxy.cn,direct
# 先复制依赖文件，利用镜像层缓存
COPY go.mod go.sum ./
RUN go mod download
# 复制源码并编译
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# 阶段 2: 运行
FROM alpine:latest
# 安装基本工具（如 curl 用于健康检查）
RUN apk --no-cache add ca-certificates curl
WORKDIR /root/
# 复制编译后的二进制文件
COPY --from=builder /app/main .
# 暴露 API 端口
EXPOSE 8080
# 运行程序
CMD ["./main"]