# FlacSentry

[https://peavers.github.io/flacsentry/](https://peavers.github.io/flacsentry/)

High-performance audio format conversion service with web dashboard and REST API. Automatically transcodes FLAC, MP3, WAV, and other formats to Apple-compatible ALAC while preserving quality and metadata.

## Features

- **Multi-format Support** - FLAC, MP3, WAV, APE, WV, OGG, Opus, AAC
- **Web Dashboard** - Real-time monitoring and control interface
- **REST API** - Programmatic access for automation
- **High Performance** - Concurrent processing with configurable worker pools
- **Smart Storage** - SQLite-backed tracking with file deduplication
- **Docker Ready** - Single container deployment
- **Structure Preservation** - Maintains original folder hierarchy
- **Metadata Retention** - Preserves all audio metadata

## Quick Start

### Docker Compose (Recommended)

```bash
git clone https://github.com/peavers/flacsentry.git
cd flacsentry
# Edit docker-compose.yml to set your music library paths
docker-compose up -d
# Access web dashboard at http://localhost
```

### Docker Run

```bash
docker run -d \
  --name flacsentry \
  -p 80:80 \
  -v /path/to/music:/input:ro \
  -v /path/to/output:/output \
  peavers/flacsentry:latest
```

## Usage

### Web Interface
Open http://localhost in your browser to access the dashboard:
- View real-time processing statistics
- Monitor job queue and progress
- Control scanning and processing

### API Access
Make requests to http://localhost/api/:
- `GET /api/status` - Service status
- `GET /api/jobs` - List jobs
- `POST /api/scan` - Trigger scan

## Configuration

Configure via environment variables in `docker-compose.yml`:

```yaml
environment:
  # Directories
  - INPUT_DIR=/input
  - OUTPUT_DIR=/output

  # Audio formats to convert (comma-separated, no spaces)
  - SUPPORTED_FORMATS=flac,mp3,wav,ape,wv,ogg,opus,aac

  # Target format for output
  - TARGET_FORMAT=alac                  # alac, aac, mp3, opus
  - TARGET_EXTENSION=m4a               # File extension

  # Performance settings (0 = auto-detect CPU cores)
  - MAX_CONCURRENT_JOBS=32
  - POLL_INTERVAL=60s

  # Logging
  - LOG_LEVEL=INFO

  # File handling
  - PRESERVE_PERMISSIONS=true
  - CLEANUP_FAILED_FILES=true
```

## Supported Formats

### Input Formats
- **FLAC** - Lossless compression
- **MP3** - Universal compatibility
- **WAV** - Uncompressed audio
- **APE** - Monkey's Audio lossless
- **WV** - WavPack lossless
- **OGG** - Ogg Vorbis
- **Opus** - Modern lossy codec
- **AAC** - Advanced Audio Coding

### Output Formats
- **ALAC** (Apple Lossless) - Perfect quality, larger files
- **AAC** - Excellent quality, smaller files
- **MP3** - Universal compatibility
- **Opus** - Modern codec, best compression

## Architecture

```
flacsentry/
├── cmd/           # Application entry point
│   └── audio-transcoder/
├── internal/      # Private packages
├── webapp/        # Web dashboard (React/TypeScript)
│   ├── src/       # Frontend source
│   └── public/    # Static assets
└── Dockerfile     # Multi-stage container build
```

## Development

```bash
# Start both server and webapp in development mode
make dev

# Individual components
make server-dev    # Go server with hot reload
make webapp-dev    # Frontend dev server

# Build everything
make all

# Run tests
make server-test

# Build Docker image
make docker-build
```

## API Reference

### Status & Control
| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/status` | GET | Service status and statistics |
| `/api/jobs` | GET | List recent conversion jobs |
| `/api/jobs` | DELETE | Clear completed jobs |
| `/api/scan` | POST | Trigger directory scan |
| `/api/pause` | POST | Pause/resume processing |

### Database Management
| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/database/files` | GET | Get all processed files (paginated) |
| `/api/database/stats` | GET | Comprehensive database statistics |
| `/api/database/clear` | DELETE | Clear database records (with filters) |
| `/api/database/export` | GET | Export database as JSON or CSV |

### Database API Examples

```bash
# Get first 50 completed files
curl "http://localhost/api/database/files?limit=50&status=completed"

# Get database statistics
curl "http://localhost/api/database/stats"

# Clear all failed conversions
curl -X DELETE "http://localhost/api/database/clear?status=failed"

# Clear everything (use with caution!)
curl -X DELETE "http://localhost/api/database/clear?all=true"

# Export database as CSV
curl "http://localhost/api/database/export?format=csv" > database.csv
```

## Advanced Configuration

### Performance Tuning
```yaml
environment:
  - MAX_CONCURRENT_JOBS=8             # More workers
  - POLL_INTERVAL=300                 # Less frequent scanning
  - CLEANUP_FAILED_FILES=true         # Auto-cleanup
```

### Apple Device Optimization
```yaml
environment:
  - TARGET_FORMAT=alac                # Lossless for iTunes
  - TARGET_EXTENSION=m4a              # Apple-compatible container
  - PRESERVE_PERMISSIONS=true         # Keep timestamps
```

## Docker Details

### Multi-stage Build
The Dockerfile uses multi-stage builds for efficiency:
1. **Webapp Build** - Node.js builds frontend
2. **Server Build** - Go builds backend
3. **Runtime** - Alpine with nginx + supervisor

### Container Architecture
- **nginx** serves webapp and proxies API
- **supervisor** manages both services
- **Go server** handles transcoding
- Single port (80) for everything
