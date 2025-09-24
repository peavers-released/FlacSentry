# Audio Transcoder Server

Go-based audio transcoding service with concurrent processing and SQLite storage.

## Features
- Multi-format support (FLAC, MP3, WAV, APE, WV, OGG, Opus, AAC)
- Concurrent processing with configurable worker pools
- SQLite-backed job tracking with deduplication
- REST API for monitoring and control
- Docker support

## Quick Start

```bash
# Build
go build -o audio-transcoder ./cmd/audio-transcoder

# Run
./audio-transcoder

# Or use Docker
docker build -t audio-transcoder .
docker run -v /path/to/music:/input -v /path/to/output:/output audio-transcoder
```

## Configuration

Configure via environment variables:
- `INPUT_DIR` - Source directory for audio files
- `OUTPUT_DIR` - Destination for transcoded files
- `TARGET_FORMAT` - Output format (default: alac)
- `MAX_CONCURRENT_JOBS` - Number of parallel conversions

## API Endpoints

- `GET /api/status` - Service status
- `GET /api/jobs` - List jobs
- `POST /api/scan` - Trigger scan
- `POST /api/pause` - Pause/resume processing

## Development

```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Run with hot reload
go install github.com/cosmtrek/air@latest
air
```