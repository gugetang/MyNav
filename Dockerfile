# syntax=docker/dockerfile:1

# ---------- Stage 1: frontend ----------
FROM node:20-alpine AS frontend

WORKDIR /app/frontend

# 先只复制依赖清单，利用 Docker 层缓存
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

# 再复制前端源码并构建
COPY frontend/ ./
RUN npm run build

# ---------- Stage 2: backend ----------
FROM golang:1.26-alpine AS backend

WORKDIR /app

# 先只复制模块清单，下载依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制 Go 源码（.dockerignore 已排除前端构建产物等）
COPY . ./

# 把前端构建产物放进 Go embed 需要的位置
COPY --from=frontend /app/frontend/dist ./frontend/dist

# 静态编译（-tags frontend：把前端构建产物 embed 进二进制）
RUN CGO_ENABLED=0 GOOS=linux go build -tags frontend -o /mynav .

# ---------- Stage 3: runtime ----------
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

COPY --from=backend /mynav /mynav

RUN mkdir -p /data

ENV MYNAV_PORT=3005 \
    MYNAV_DATA_DIR=/data

EXPOSE 3005

VOLUME /data

ENTRYPOINT ["/mynav"]
