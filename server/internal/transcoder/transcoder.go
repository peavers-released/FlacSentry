package transcoder

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chris/audio-transcoder/internal/config"
	"github.com/chris/audio-transcoder/internal/logger"
	"github.com/chris/audio-transcoder/internal/storage"
	"github.com/chris/audio-transcoder/pkg/ffmpeg"
	"go.uber.org/zap"
)

type Stats struct {
	FilesFound     atomic.Int64
	FilesProcessed atomic.Int64
	FilesSkipped   atomic.Int64
	FilesFailed    atomic.Int64
	BytesInput     atomic.Int64
	BytesOutput    atomic.Int64
	StartTime      time.Time
}

type Transcoder struct {
	config    *config.Config
	logger    logger.Logger
	storage   storage.Storage
	converter ffmpeg.Converter
	wg        sync.WaitGroup
	semaphore chan struct{}
	ctx       context.Context
	cancel    context.CancelFunc
	stats     *Stats
}

func New(cfg *config.Config, log logger.Logger) (*Transcoder, error) {
	if err := validateDependencies(cfg, log); err != nil {
		return nil, err
	}

	if err := ensureDirectories(cfg); err != nil {
		return nil, err
	}

	stor, err := storage.NewSQLiteStorage(cfg.DBFile)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage: %w", err)
	}

	converter := ffmpeg.New(log.With(zap.String("component", "ffmpeg")))

	ctx, cancel := context.WithCancel(context.Background())

	semaphoreSize := normalizeSemaphoreSize(cfg.MaxConcurrentJobs)

	return &Transcoder{
		config:    cfg,
		logger:    log,
		storage:   stor,
		converter: converter,
		semaphore: make(chan struct{}, semaphoreSize),
		ctx:       ctx,
		cancel:    cancel,
		stats:     &Stats{StartTime: time.Now()},
	}, nil
}

func (t *Transcoder) Run(ctx context.Context) error {
	t.logger.Info("Starting audio transcoder service",
		zap.String("input_dir", t.config.InputDir),
		zap.String("output_dir", t.config.OutputDir),
		zap.String("target_format", t.config.TargetFormat),
		zap.Int("max_concurrent_jobs", t.config.MaxConcurrentJobs),
	)

	t.performInitialScan()

	return t.runMainLoop(ctx)
}

func (t *Transcoder) scanAndProcess() error {
	t.stats.FilesFound.Store(0)

	if err := t.validateInputDirectory(); err != nil {
		return err
	}

	formatMap := t.buildFormatMap()

	files, err := t.collectAudioFiles(formatMap)

	if err != nil {
		return fmt.Errorf("directory walk failed: %w", err)
	}

	if len(files) == 0 {
		t.logger.Debug("No audio files found")
		return nil
	}

	t.logger.Info("Starting file processing",
		zap.Int("total_files", len(files)),
		zap.Int("max_concurrent", t.config.MaxConcurrentJobs),
	)

	t.processFiles(files)

	t.logProcessingComplete()

	return nil
}

func (t *Transcoder) shouldProcess(sourcePath string) (bool, error) {
	if t.config.ForceReprocess {
		return true, nil
	}

	info, err := os.Stat(sourcePath)
	if err != nil {
		return false, fmt.Errorf("failed to stat file: %w", err)
	}

	hash := t.calculateFileHash(sourcePath, info)

	processed, err := t.storage.IsProcessed(hash)
	if err != nil {
		return false, fmt.Errorf("failed to check processing status: %w", err)
	}

	if processed {
		outputPath := t.getOutputPath(sourcePath)
		if _, err := os.Stat(outputPath); err == nil {
			return false, nil
		}
		t.logger.Debug("Output file missing, will reprocess",
			zap.String("file", filepath.Base(sourcePath)))
	}

	return true, nil
}

func (t *Transcoder) processFile(sourcePath string) error {
	info, err := os.Stat(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to stat source file: %w", err)
	}

	relPath, err := filepath.Rel(t.config.InputDir, sourcePath)
	if err != nil {
		return fmt.Errorf("failed to get relative path: %w", err)
	}

	outputPath := t.getOutputPath(sourcePath)
	outputDir := filepath.Dir(outputPath)

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	hash := t.calculateFileHash(sourcePath, info)

	t.logger.Info("Converting file",
		zap.String("source", relPath),
		zap.String("format", t.config.TargetFormat),
	)

	ctx, cancel := context.WithTimeout(t.ctx, 10*time.Minute)
	defer cancel()

	outputSize, err := t.converter.Convert(ctx, sourcePath, outputPath, t.config.GetCodec())
	if err != nil {
		return t.handleConversionFailure(err, relPath, hash, info, outputPath)
	}

	if t.config.PreservePermissions {
		t.preserveFileTimestamps(outputPath, info)
	}

	t.recordSuccessfulConversion(relPath, hash, info, outputPath, outputSize)

	t.updateStatisticsAndLog(info, outputSize, sourcePath)

	return nil
}

func (t *Transcoder) getOutputPath(sourcePath string) string {
	relPath, _ := filepath.Rel(t.config.InputDir, sourcePath)
	outputDir := filepath.Join(t.config.OutputDir, filepath.Dir(relPath))
	baseName := strings.TrimSuffix(filepath.Base(sourcePath), filepath.Ext(sourcePath))
	return filepath.Join(outputDir, baseName+"."+t.config.TargetExtension)
}

func (t *Transcoder) calculateFileHash(path string, info os.FileInfo) string {
	relPath, _ := filepath.Rel(t.config.InputDir, path)
	data := fmt.Sprintf("%s:%d:%d", relPath, info.Size(), info.ModTime().Unix())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (t *Transcoder) printStats() {
	uptime := time.Since(t.stats.StartTime)
	processedCount, err := t.storage.GetProcessedCount()
	if err != nil {
		t.logger.Error("Failed to get processed count", zap.Error(err))
		processedCount = 0
	}

	t.logger.Info("Statistics",
		zap.Duration("uptime", uptime),
		zap.Int64("files_found", t.stats.FilesFound.Load()),
		zap.Int64("files_processed", t.stats.FilesProcessed.Load()),
		zap.Int64("files_skipped", t.stats.FilesSkipped.Load()),
		zap.Int64("files_failed", t.stats.FilesFailed.Load()),
		zap.Float64("input_gb", float64(t.stats.BytesInput.Load())/1073741824),
		zap.Float64("output_gb", float64(t.stats.BytesOutput.Load())/1073741824),
		zap.Int64("total_in_database", processedCount),
	)
}

func (t *Transcoder) Shutdown() error {
	t.logger.Info("Shutting down transcoder...")
	t.cancel()
	t.wg.Wait()
	t.printStats()

	if err := t.storage.Close(); err != nil {
		return fmt.Errorf("failed to close storage: %w", err)
	}

	return nil
}

func (t *Transcoder) GetStats() *Stats {
	return t.stats
}

func (t *Transcoder) GetDatabaseFiles(limit, offset int, status, format string) ([]storage.FileRecord, int64, error) {
	return t.storage.GetFiles(limit, offset, status, format)
}

func (t *Transcoder) GetDatabaseStats() (*storage.DatabaseStats, error) {
	return t.storage.GetStats()
}

func (t *Transcoder) ClearDatabaseRecords(all bool, status, format string) (int64, error) {
	return t.storage.ClearRecords(all, status, format)
}

func (t *Transcoder) GetRecentJobs(limit int) []JobInfo {
	return []JobInfo{}
}

type JobInfo struct {
	ID             string
	FileName       string
	Status         string
	Progress       int
	ProcessingTime int64
	InputSize      int64
	OutputSize     int64
	Error          string
}

func (t *Transcoder) ClearCompletedJobs() error {
	return nil
}

func (t *Transcoder) ScanNow() {
	go func() {
		if err := t.scanAndProcess(); err != nil {
			t.logger.Error("Failed to scan and process", zap.Error(err))
		}
	}()
}

func (t *Transcoder) TogglePause() {}

func (t *Transcoder) IsPaused() bool {
	return false
}

func validateDependencies(cfg *config.Config, log logger.Logger) error {
	if cfg == nil {
		return fmt.Errorf("config is required")
	}
	if log == nil {
		return fmt.Errorf("logger is required")
	}
	return nil
}

func ensureDirectories(cfg *config.Config) error {
	if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	dbDir := filepath.Dir(cfg.DBFile)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}
	return nil
}

func normalizeSemaphoreSize(size int) int {
	if size <= 0 {
		return 1
	}
	return size
}

func (t *Transcoder) performInitialScan() {
	t.logger.Info("Performing initial scan...")
	if err := t.scanAndProcess(); err != nil {
		t.logger.Error("Initial scan failed", zap.Error(err))
	}
	t.printStats()
}

func (t *Transcoder) runMainLoop(ctx context.Context) error {
	ticker := time.NewTicker(t.config.PollInterval)
	statsTicker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	defer statsTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			t.logger.Info("Shutdown signal received")
			return t.Shutdown()
		case <-t.ctx.Done():
			return nil
		case <-ticker.C:
			if err := t.scanAndProcess(); err != nil {
				t.logger.Error("Scan failed", zap.Error(err))
			}
		case <-statsTicker.C:
			t.printStats()
		}
	}
}

func (t *Transcoder) validateInputDirectory() error {
	if _, err := os.Stat(t.config.InputDir); err != nil {
		return fmt.Errorf("cannot access input directory %s: %w", t.config.InputDir, err)
	}
	return nil
}

func (t *Transcoder) buildFormatMap() map[string]bool {
	formatMap := make(map[string]bool)
	for _, fmt := range t.config.SupportedFormats {
		formatMap[strings.ToLower(fmt)] = true
	}
	return formatMap
}

func (t *Transcoder) collectAudioFiles(formatMap map[string]bool) ([]string, error) {
	var files []string
	t.logger.Info("Scanning directory", zap.String("path", t.config.InputDir))

	err := filepath.WalkDir(t.config.InputDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			t.logger.Warn("Error accessing path", zap.String("path", path), zap.Error(err))
			return nil
		}

		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
		if formatMap[ext] {
			files = append(files, path)
			t.stats.FilesFound.Add(1)

			if len(files)%1000 == 0 {
				t.logger.Debug("Scan progress", zap.Int("files_found", len(files)))
			}
		}

		return nil
	})

	return files, err
}

func (t *Transcoder) processFiles(files []string) {
	var processedCount int

	for _, file := range files {
		select {
		case <-t.ctx.Done():
			return
		default:
			shouldProcess, err := t.shouldProcess(file)
			if err != nil {
				t.logger.Error("Error checking file", zap.String("file", file), zap.Error(err))
				continue
			}

			if shouldProcess {
				t.wg.Add(1)
				t.semaphore <- struct{}{}
				go func(f string) {
					defer t.wg.Done()
					defer func() { <-t.semaphore }()

					if err := t.processFile(f); err != nil {
						t.logger.Error("Failed to process file",
							zap.String("file", filepath.Base(f)),
							zap.Error(err),
						)
						t.stats.FilesFailed.Add(1)
					}
				}(file)
			} else {
				t.stats.FilesSkipped.Add(1)
			}

			processedCount++
			if processedCount%100 == 0 {
				t.logger.Debug("Processing progress",
					zap.Int("checked", processedCount),
					zap.Int("total", len(files)),
				)
			}
		}
	}

	t.wg.Wait()
}

func (t *Transcoder) logProcessingComplete() {
	t.logger.Info("Processing complete",
		zap.Int64("found", t.stats.FilesFound.Load()),
		zap.Int64("processed", t.stats.FilesProcessed.Load()),
		zap.Int64("skipped", t.stats.FilesSkipped.Load()),
		zap.Int64("failed", t.stats.FilesFailed.Load()),
	)
}

func (t *Transcoder) handleConversionFailure(err error, relPath, hash string, info os.FileInfo, outputPath string) error {
	if t.config.CleanupFailedFiles {
		os.Remove(outputPath)
	}

	failRecord := &storage.FileRecord{
		SourcePath:  relPath,
		SourceHash:  hash,
		SourceSize:  info.Size(),
		SourceMtime: info.ModTime().Unix(),
		OutputPath:  outputPath,
		OutputSize:  0,
		Format:      t.config.TargetFormat,
		Status:      "failed",
		ErrorMsg:    err.Error(),
		ProcessedAt: time.Now(),
	}

	if storageErr := t.storage.RecordFileProcessing(failRecord); storageErr != nil {
		t.logger.Warn("Failed to record failed conversion",
			zap.String("file", filepath.Base(relPath)),
			zap.Error(storageErr),
		)
	}

	return fmt.Errorf("conversion failed: %w", err)
}

func (t *Transcoder) preserveFileTimestamps(outputPath string, info os.FileInfo) {
	if err := os.Chtimes(outputPath, info.ModTime(), info.ModTime()); err != nil {
		t.logger.Warn("Failed to preserve timestamps",
			zap.String("file", filepath.Base(outputPath)),
			zap.Error(err),
		)
	}
}

func (t *Transcoder) recordSuccessfulConversion(relPath, hash string, info os.FileInfo, outputPath string, outputSize int64) {
	record := &storage.FileRecord{
		SourcePath:  relPath,
		SourceHash:  hash,
		SourceSize:  info.Size(),
		SourceMtime: info.ModTime().Unix(),
		OutputPath:  outputPath,
		OutputSize:  outputSize,
		Format:      t.config.TargetFormat,
		Status:      "completed",
		ProcessedAt: time.Now(),
	}

	if err := t.storage.RecordFileProcessing(record); err != nil {
		t.logger.Warn("Failed to record file processing",
			zap.String("file", filepath.Base(relPath)),
			zap.Error(err),
		)
	}
}

func (t *Transcoder) updateStatisticsAndLog(info os.FileInfo, outputSize int64, sourcePath string) {
	t.stats.FilesProcessed.Add(1)
	t.stats.BytesInput.Add(info.Size())
	t.stats.BytesOutput.Add(outputSize)

	reduction := float64(info.Size()-outputSize) * 100 / float64(info.Size())
	t.logger.Info("Conversion complete",
		zap.String("file", filepath.Base(sourcePath)),
		zap.Float64("input_mb", float64(info.Size())/1048576),
		zap.Float64("output_mb", float64(outputSize)/1048576),
		zap.Float64("reduction_percent", reduction),
	)
}
