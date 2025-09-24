.PHONY: all server webapp docs docker clean help

# Variables
DOCKER_IMAGE=audio-transcoder:latest

# Server targets
server-build:
	cd server && go build -o bin/audio-transcoder ./cmd/audio-transcoder

server-test:
	cd server && go test -v ./...

server-run: server-build
	@mkdir -p .dev/input .dev/output .dev/state
	cd server && \
	INPUT_DIR=../.dev/input \
	OUTPUT_DIR=../.dev/output \
	DB_FILE=../.dev/state/transcoder.db \
	API_PORT=8081 \
	LOG_LEVEL=INFO \
	TARGET_FORMAT=alac \
	TARGET_EXTENSION=m4a \
	SUPPORTED_FORMATS=flac,mp3,wav,ape,wv,ogg,opus,aac \
	MAX_CONCURRENT_JOBS=2 \
	./bin/audio-transcoder

server-dev:
	@mkdir -p .dev/input .dev/output .dev/state
	@if ! command -v air >/dev/null 2>&1; then \
		echo "Installing air..."; \
		go install github.com/air-verse/air@latest; \
	fi
	cd server && \
	INPUT_DIR=../.dev/input \
	OUTPUT_DIR=../.dev/output \
	DB_FILE=../.dev/state/transcoder.db \
	API_PORT=8081 \
	LOG_LEVEL=DEBUG \
	TARGET_FORMAT=alac \
	TARGET_EXTENSION=m4a \
	SUPPORTED_FORMATS=flac,mp3,wav,ape,wv,ogg,opus,aac \
	MAX_CONCURRENT_JOBS=2 \
	$(shell go env GOPATH)/bin/air

# Webapp targets
webapp-install:
	cd webapp && npm install

webapp-dev: webapp-install
	cd webapp && npm run dev

webapp-build: webapp-install
	cd webapp && npm run build

# Docker targets
docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# Documentation
docs-serve:
	@which python3 > /dev/null && python3 -m http.server -d docs 8000 || (cd docs && python -m SimpleHTTPServer 8000)

# Development targets
dev:
	@echo "Starting all services in development mode..."
	@echo "Place test audio files in .dev/input/ directory"
	@echo "Server API: http://localhost:8081"
	@echo "Web Interface: http://localhost:5173"
	@echo ""
	@trap 'kill %1 %2' INT; \
		$(MAKE) server-dev & \
		$(MAKE) webapp-dev & \
		wait

# Clean build artifacts
clean:
	rm -rf server/bin/
	rm -rf webapp/dist/
	rm -rf webapp/node_modules/

# Clean development data
clean-dev:
	rm -rf .dev/input/* .dev/output/* .dev/state/*
	@echo "Cleared development directories"

# Full build
all: server-build webapp-build

# Help
help:
	@echo "Available targets:"
	@echo ""
	@echo "  Development:"
	@echo "    dev          - Run both server and webapp in dev mode"
	@echo "    server-dev   - Run server with hot reload (.dev/ directories)"
	@echo "    server-run   - Run built server binary (.dev/ directories)"
	@echo "    webapp-dev   - Run webapp dev server"
	@echo ""
	@echo "  Build:"
	@echo "    all          - Build everything locally"
	@echo "    server-build - Build server binary"
	@echo "    webapp-build - Build webapp for production"
	@echo ""
	@echo "  Docker (Production):"
	@echo "    docker-build - Build unified Docker image"
	@echo "    docker-up    - Start with Docker Compose"
	@echo "    docker-down  - Stop containers"
	@echo "    docker-logs  - View container logs"
	@echo ""
	@echo "  Other:"
	@echo "    docs-serve   - Preview GitHub Pages locally"
	@echo "    server-test  - Run server tests"
	@echo "    clean        - Remove build artifacts"
	@echo "    clean-dev    - Clear development data (.dev/ directories)"
	@echo "    help         - Show this help"