# Build the React client first so the release image only needs the Go binary.
FROM node:24-alpine AS web-builder
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS api-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
COPY --from=web-builder /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/learnloop ./cmd/server

FROM alpine:3.22
RUN addgroup -S learnloop && adduser -S -G learnloop learnloop
WORKDIR /app
COPY --from=api-builder /out/learnloop ./learnloop
COPY --from=api-builder /src/web/dist ./web/dist
RUN mkdir -p /data/uploads && chown -R learnloop:learnloop /app /data
USER learnloop
ENV LEARNLOOP_DATABASE_DSN=/data/learnloop.db \
    LEARNLOOP_STORAGE_UPLOAD_DIR=/data/uploads \
    LEARNLOOP_WEB_DIST_DIR=/app/web/dist
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["/app/learnloop"]
