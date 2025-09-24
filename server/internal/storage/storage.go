package storage

import "time"

type FileRecord struct {
	ID          int64     `json:"id"`
	SourcePath  string    `json:"sourcePath"`
	SourceHash  string    `json:"sourceHash"`
	SourceSize  int64     `json:"sourceSize"`
	SourceMtime int64     `json:"sourceMtime"`
	OutputPath  string    `json:"outputPath"`
	OutputSize  int64     `json:"outputSize"`
	Format      string    `json:"format"`
	Status      string    `json:"status"`
	ErrorMsg    string    `json:"errorMessage,omitempty"`
	ProcessedAt time.Time `json:"processedAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type DatabaseStats struct {
	TotalFiles      int64                  `json:"totalFiles"`
	CompletedFiles  int64                  `json:"completedFiles"`
	FailedFiles     int64                  `json:"failedFiles"`
	ProcessingFiles int64                  `json:"processingFiles"`
	TotalInputSize  int64                  `json:"totalInputSize"`
	TotalOutputSize int64                  `json:"totalOutputSize"`
	ByFormat        map[string]FormatStats `json:"byFormat"`
	ByStatus        map[string]int64       `json:"byStatus"`
}

type FormatStats struct {
	Count      int64 `json:"count"`
	InputSize  int64 `json:"inputSize"`
	OutputSize int64 `json:"outputSize"`
}

type Storage interface {
	IsProcessed(hash string) (bool, error)
	MarkProcessed(hash string) error
	RecordFileProcessing(record *FileRecord) error
	UpdateFileStatus(hash, status, errorMsg string) error
	GetProcessedCount() (int64, error)
	GetFiles(limit, offset int, status, format string) ([]FileRecord, int64, error)
	GetStats() (*DatabaseStats, error)
	ClearRecords(all bool, status, format string) (int64, error)
	Close() error
}
