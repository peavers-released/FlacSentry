#!/bin/bash

set -euo pipefail

# Volume mount points from docker-compose
MUSIC_PATH="/input"
APPLE_MUSIC_PATH="/output"

log() {
    echo "$(date '+%Y-%m-%d %H:%M:%S') [ENTRYPOINT] $1"
}

log "Starting Audio Transcoder"

# Create mount points
mkdir -p "$MUSIC_PATH"
mkdir -p "$APPLE_MUSIC_PATH"

# Verify mount and directories
if [[ -d "$MUSIC_PATH" ]]; then
    file_count=$(find "$MUSIC_PATH" -name "*.flac" -o -name "*.mp3" | wc -l || echo "0")
    log "Found $file_count audio files in $MUSIC_PATH"
else
    log "WARNING: Music directory $MUSIC_PATH not found"
fi

if [[ ! -d "$APPLE_MUSIC_PATH" ]]; then
    log "Creating output directory $APPLE_MUSIC_PATH"
    mkdir -p "$APPLE_MUSIC_PATH"
fi

# Set environment variables for the transcoder
export INPUT_DIR="$MUSIC_PATH"
export OUTPUT_DIR="$APPLE_MUSIC_PATH"

log "Starting audio transcoder..."
log "Input: $INPUT_DIR"
log "Output: $OUTPUT_DIR"

# Graceful shutdown handler
cleanup() {
    log "Shutting down..."
    if mountpoint -q /mnt/media; then
        log "Unmounting NFS share..."
        umount /mnt/media || log "Warning: Failed to unmount NFS share"
    fi
    exit 0
}

trap cleanup SIGTERM SIGINT

# Start the transcoder
exec /app/audio-transcoder