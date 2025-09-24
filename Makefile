.PHONY: all server webapp docs docker clean help

# ==============================================================================
# Variables
# ==============================================================================
DOCKER_IMAGE = peavers/flacsentry:latest
GOPATH := $(shell go env GOPATH)

# ==============================================================================
# Main Targets
# ==============================================================================
all: server-build webapp-build
	@echo "Build complete"

help:
	@echo "FlacSentry Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make dev          Run both server and webapp in development mode"
	@echo "  make all          Build everything for production"
	@echo "  make docker-build Build Docker image"
	@echo ""
	@echo "Development:"
	@echo "  make dev          Run both server and webapp with hot reload"
	@echo "  make server-dev   Run server with hot reload"
	@echo "  make webapp-dev   Run webapp development server"
	@echo "  make server-run   Run built server binary"
	@echo ""
	@echo "Building:"
	@echo "  make all          Build server and webapp"
	@echo "  make server-build Build server binary"
	@echo "  make webapp-build Build webapp for production"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-build Build Docker image"
	@echo "  make docker-up    Start with docker-compose"
	@echo "  make docker-down  Stop containers"
	@echo "  make docker-logs  View container logs"
	@echo ""
	@echo "Testing:"
	@echo "  make server-test  Run server tests"
	@echo ""
	@echo "Utilities:"
	@echo "  make docs-serve   Preview documentation locally"
	@echo "  make clean        Remove all build artifacts"
	@echo "  make clean-dev    Clear development data"

# ==============================================================================
# Development
# ==============================================================================
dev:
	@echo "Starting FlacSentry in development mode..."
	@echo "Place test audio files in .dev/input/ directory"
	@echo "Server API: http://localhost:8081"
	@echo "Web Interface: http://localhost:5173"
	@echo ""
	@trap 'kill %1 %2' INT; \
		$(MAKE) server-dev & \
		$(MAKE) webapp-dev & \
		wait

# ==============================================================================
# Server Targets
# ==============================================================================
server-build:
	cd server && go build -o bin/audio-transcoder ./cmd/audio-transcoder

server-test:
	cd server && go test -v ./...

server-run: server-build
	@mkdir -p .dev/input .dev/output .dev/state
	cd server && \
	INPUT_DIR=../.dev/input \
	OUTPUT_DIR=../.dev/output \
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
	API_PORT=8081 \
	LOG_LEVEL=DEBUG \
	TARGET_FORMAT=alac \
	TARGET_EXTENSION=m4a \
	SUPPORTED_FORMATS=flac,mp3,wav,ape,wv,ogg,opus,aac \
	MAX_CONCURRENT_JOBS=2 \
	$(GOPATH)/bin/air

# ==============================================================================
# Webapp Targets
# ==============================================================================
webapp-install:
	cd webapp && npm install

webapp-dev: webapp-install
	cd webapp && npm run dev

webapp-build: webapp-install
	cd webapp && npm run build

# ==============================================================================
# Docker Targets
# ==============================================================================
docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-restart: docker-down docker-up

# ==============================================================================
# Cleanup
# ==============================================================================
clean:
	rm -rf server/bin/
	rm -rf webapp/dist/
	rm -rf webapp/node_modules/
	@echo "Cleaned build artifacts"

clean-dev:
	rm -rf .dev/input/* .dev/output/* .dev/state/*
	@echo "Cleared development directories"

clean-all: clean clean-dev
	@echo "All clean"