### 构建阶段：编译 Go 二进制
FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/golang:1.24-alpine3.22 AS builder

WORKDIR /app

RUN go env -w GOPROXY=https://goproxy.cn,direct


# 预先拉取依赖，加快构建
COPY go.mod go.sum ./
RUN go mod download

# 拷贝源代码并编译
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o gin-statistic .


### FFmpeg 下载阶段（中间层，用于缓存 ffmpeg 静态包）
FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/alpine:3.22 AS ffmpeg-builder

ARG FFMPEG_VERSION="b6.0"
ARG FFMPEG_URL="https://registry.npmmirror.com/-/binary/ffmpeg-static/${FFMPEG_VERSION}/ffmpeg-linux-x64"
ARG FFPROBE_URL="https://registry.npmmirror.com/-/binary/ffmpeg-static/${FFMPEG_VERSION}/ffprobe-linux-x64"
RUN wget -O /tmp/ffmpeg ${FFMPEG_URL}
RUN wget -O /tmp/ffprobe ${FFMPEG_URL}

### 运行阶段：Alpine + 静态 ffmpeg
FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/alpine:3.22

WORKDIR /app


# 仅从 ffmpeg-builder 拷贝 ffmpeg/ffprobe，可避免中间层的临时文件进入最终镜像
COPY --from=ffmpeg-builder /tmp/ffmpeg /usr/local/bin/ffmpeg
COPY --from=ffmpeg-builder /tmp/ffprobe /usr/local/bin/ffprobe
RUN chmod +x /usr/local/bin/ffmpeg /usr/local/bin/ffprobe

# 创建数据目录：任务存储、输出、共享存储、本地缓存
RUN mkdir -p /data/tasks /data/output /data/shared /data/tmp

# 拷贝编译好的服务
COPY --from=builder /app/gin-statistic /app/gin-statistic

# 配置环境变量，与你的 config.Config 字段保持一致
ENV HTTP_PORT=8080 \
    GRPC_PORT=50051 \
    MONGODB_URI=mongodb://mongo:27017 \
    MONGODB_DATABASE=click_statistics \
    MONGODB_COLLECTION=clicks \
    LOG_LEVEL=info \
    LOG_FILE=/app \
    TRANSCODE_STORAGE_TYPE=file \
    TRANSCODE_FILE_ROOT=/data/tasks \
    FFMPEG_PATH=ffmpeg \
    FFMPEG_OUTPUT_ROOT=/data/output \
    FFMPEG_OUTPUT_BASE_URL=/out \
    SHARED_ROOT_DIR=/data/shared \
    TEMP_DIR=/data/tmp

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.tuna.tsinghua.edu.cn/g' /etc/apk/repositories


# 暴露 HTTP / gRPC 端口
EXPOSE 8080 50051

# 启动服务
CMD ["/app/gin-statistic"]
