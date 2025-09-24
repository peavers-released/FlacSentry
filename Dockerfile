# Multi-stage build for both webapp and server

# Stage 1: Build webapp
FROM node:18-alpine AS webapp-builder
WORKDIR /webapp
COPY webapp/package*.json ./
RUN npm ci
COPY webapp/ ./
RUN npm run build

# Stage 2: Build Go server
FROM golang:1.21-alpine AS server-builder
WORKDIR /build

# Install build dependencies for SQLite
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Copy go mod files
COPY server/go.mod server/go.sum ./

# Download dependencies
RUN go mod download

# Copy server source code
COPY server/ ./

# Build the binary (CGO needed for SQLite)
RUN CGO_ENABLED=1 go build -o audio-transcoder ./cmd/audio-transcoder

# Stage 3: Final runtime image
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache \
    ffmpeg \
    ca-certificates \
    tzdata \
    sqlite \
    nginx \
    supervisor

# Create app directory
WORKDIR /app

# Copy server binary from builder
COPY --from=server-builder /build/audio-transcoder /app/

# Copy webapp dist from builder
COPY --from=webapp-builder /webapp/dist /app/webapp/

# Copy server entrypoint script
COPY server/entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

# Copy nginx config for serving webapp
COPY nginx.conf /etc/nginx/nginx.conf

# Copy supervisor config for running both services
COPY supervisord.conf /etc/supervisord.conf

# Create necessary directories
RUN mkdir -p /app/state /run/nginx

# Environment variables with defaults
ENV INPUT_DIR=/input \
    OUTPUT_DIR=/output \
    DB_FILE=/app/state/transcoder.db \
    POLL_INTERVAL=30 \
    MAX_CONCURRENT_JOBS=0 \
    LOG_LEVEL=INFO \
    PRESERVE_PERMISSIONS=true \
    CLEANUP_FAILED_FILES=true \
    SUPPORTED_FORMATS=flac,mp3,wav,ape,wv,ogg,opus,aac \
    TARGET_FORMAT=alac \
    TARGET_EXTENSION=m4a \
    FORCE_REPROCESS=false \
    API_ENABLED=true \
    API_PORT=8080

# Expose port 80 for web interface
EXPOSE 80

# Health check
HEALTHCHECK --interval=30s --timeout=3s \
  CMD wget -q --spider http://localhost/api/status || exit 1

# Volume mounts
VOLUME ["/input", "/output", "/app/state"]

# Run supervisor to manage both nginx and the server
CMD ["/usr/bin/supervisord", "-c", "/etc/supervisord.conf"]