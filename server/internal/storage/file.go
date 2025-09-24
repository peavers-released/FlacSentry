package storage

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

type FileStorage struct {
	mu        sync.RWMutex
	filePath  string
	processed map[string]bool
}

func NewFileStorage(filePath string) (Storage, error) {
	fs := &FileStorage{
		filePath:  filePath,
		processed: make(map[string]bool),
	}

	if err := fs.load(); err != nil {
		return nil, fmt.Errorf("failed to load state file: %w", err)
	}

	return fs, nil
}

func (fs *FileStorage) load() error {
	file, err := os.Open(fs.filePath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	fs.mu.Lock()
	defer fs.mu.Unlock()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		hash := strings.TrimSpace(scanner.Text())
		if hash != "" {
			fs.processed[hash] = true
		}
	}

	return scanner.Err()
}

func (fs *FileStorage) IsProcessed(hash string) (bool, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	return fs.processed[hash], nil
}

func (fs *FileStorage) MarkProcessed(hash string) error {
	fs.mu.Lock()
	fs.processed[hash] = true
	fs.mu.Unlock()

	file, err := os.OpenFile(fs.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open state file: %w", err)
	}
	defer file.Close()

	if _, err := fmt.Fprintln(file, hash); err != nil {
		return fmt.Errorf("failed to write to state file: %w", err)
	}

	return nil
}

func (fs *FileStorage) GetProcessedCount() (int64, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	return int64(len(fs.processed)), nil
}

func (fs *FileStorage) GetFiles(limit, offset int, status, format string) ([]FileRecord, int64, error) {
	return []FileRecord{}, 0, nil
}

func (fs *FileStorage) GetStats() (*DatabaseStats, error) {
	fs.mu.RLock()
	count := int64(len(fs.processed))
	fs.mu.RUnlock()

	return &DatabaseStats{
		TotalFiles:     count,
		CompletedFiles: count,
		ByFormat:       make(map[string]FormatStats),
		ByStatus:       map[string]int64{"completed": count},
	}, nil
}

func (fs *FileStorage) ClearRecords(all bool, status, format string) (int64, error) {
	if !all {
		return 0, fmt.Errorf("file storage only supports clearing all records (use all=true)")
	}

	fs.mu.Lock()
	count := int64(len(fs.processed))
	fs.processed = make(map[string]bool)
	fs.mu.Unlock()

	if err := os.Truncate(fs.filePath, 0); err != nil {
		return 0, fmt.Errorf("failed to clear state file: %w", err)
	}

	return count, nil
}

func (fs *FileStorage) RecordFileProcessing(record *FileRecord) error {
	return fs.MarkProcessed(record.SourceHash)
}

func (fs *FileStorage) UpdateFileStatus(hash, status, errorMsg string) error {
	return nil
}

func (fs *FileStorage) Close() error {
	return nil
}
