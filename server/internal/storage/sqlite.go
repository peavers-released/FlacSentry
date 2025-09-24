package storage

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type SQLiteStorage struct {
	db *sql.DB
}

func NewSQLiteStorage(dbPath string) (Storage, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	configureConnectionPool(db)

	s := &SQLiteStorage{db: db}

	if err := s.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return s, nil
}

func (s *SQLiteStorage) initSchema() error {
	if err := s.createTables(); err != nil {
		return err
	}
	return s.migrateIfNeeded()
}

func (s *SQLiteStorage) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS processed_files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source_path TEXT NOT NULL,
		source_hash TEXT NOT NULL UNIQUE,
		source_size INTEGER NOT NULL,
		source_mtime INTEGER NOT NULL,
		output_path TEXT NOT NULL,
		output_size INTEGER DEFAULT 0,
		format TEXT NOT NULL,
		status TEXT NOT NULL CHECK(status IN ('processing', 'completed', 'failed', 'skipped')),
		error_message TEXT,
		processed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_source_path ON processed_files(source_path);
	CREATE INDEX IF NOT EXISTS idx_source_hash ON processed_files(source_hash);
	CREATE INDEX IF NOT EXISTS idx_status ON processed_files(status);
	CREATE INDEX IF NOT EXISTS idx_format ON processed_files(format);
	CREATE INDEX IF NOT EXISTS idx_processed_at ON processed_files(processed_at);

	-- Create trigger to update updated_at timestamp
	CREATE TRIGGER IF NOT EXISTS update_processed_files_updated_at
		AFTER UPDATE ON processed_files
		FOR EACH ROW
	BEGIN
		UPDATE processed_files SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
	END;

	-- Migration: Check if old schema exists and migrate
	PRAGMA table_info(processed_files);
	`

	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}
	return nil
}

func (s *SQLiteStorage) migrateIfNeeded() error {
	columnCount, err := s.checkNewColumns()
	if err != nil {
		return err
	}

	if columnCount == 0 {
		return s.clearOldData()
	}

	return nil
}

func (s *SQLiteStorage) IsProcessed(hash string) (bool, error) {
	var status string
	query := `SELECT status FROM processed_files WHERE source_hash = ? LIMIT 1`

	err := s.db.QueryRow(query, hash).Scan(&status)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check processed status: %w", err)
	}

	return status == "completed" || status == "failed", nil
}

func (s *SQLiteStorage) MarkProcessed(hash string) error {
	query := `
		INSERT OR REPLACE INTO processed_files
		(source_hash, source_path, source_size, source_mtime, output_path, format, status, processed_at)
		VALUES (?, 'unknown', 0, 0, 'unknown', 'unknown', 'completed', ?)
	`

	if _, err := s.db.Exec(query, hash, time.Now()); err != nil {
		return fmt.Errorf("failed to mark as processed: %w", err)
	}

	return nil
}

func (s *SQLiteStorage) GetProcessedCount() (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM processed_files WHERE status = 'completed'`

	if err := s.db.QueryRow(query).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to get processed count: %w", err)
	}

	return count, nil
}

func (s *SQLiteStorage) GetFiles(limit, offset int, status, format string) ([]FileRecord, int64, error) {
	whereClause, args := buildWhereClause(status, format)

	total, err := s.getTotalCount(whereClause, args)
	if err != nil {
		return nil, 0, err
	}

	files, err := s.queryFiles(whereClause, args, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	return files, total, nil
}

func (s *SQLiteStorage) GetStats() (*DatabaseStats, error) {
	stats := &DatabaseStats{
		ByFormat: make(map[string]FormatStats),
		ByStatus: make(map[string]int64),
	}

	if err := s.getOverallStats(stats); err != nil {
		return nil, err
	}

	if err := s.getFormatStats(stats); err != nil {
		return nil, err
	}

	if err := s.getStatusStats(stats); err != nil {
		return nil, err
	}

	return stats, nil
}

func (s *SQLiteStorage) ClearRecords(all bool, status, format string) (int64, error) {
	if all {
		return s.clearAllRecords()
	}

	return s.clearFilteredRecords(status, format)
}

func (s *SQLiteStorage) RecordFileProcessing(record *FileRecord) error {
	query := `
		INSERT OR REPLACE INTO processed_files
		(source_path, source_hash, source_size, source_mtime, output_path, output_size, format, status, error_message, processed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.Exec(query,
		record.SourcePath, record.SourceHash, record.SourceSize, record.SourceMtime,
		record.OutputPath, record.OutputSize, record.Format, record.Status,
		record.ErrorMsg, record.ProcessedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to record file processing: %w", err)
	}

	return nil
}

func (s *SQLiteStorage) UpdateFileStatus(hash, status, errorMsg string) error {
	query := `
		UPDATE processed_files
		SET status = ?, error_message = ?, updated_at = CURRENT_TIMESTAMP
		WHERE source_hash = ?
	`

	_, err := s.db.Exec(query, status, errorMsg, hash)
	if err != nil {
		return fmt.Errorf("failed to update file status: %w", err)
	}

	return nil
}

func (s *SQLiteStorage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func configureConnectionPool(db *sql.DB) {
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
}

func (s *SQLiteStorage) checkNewColumns() (int, error) {
	var columnCount int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM pragma_table_info('processed_files')
		WHERE name IN ('source_path', 'source_size', 'format')
	`).Scan(&columnCount)
	return columnCount, err
}

func (s *SQLiteStorage) clearOldData() error {
	var oldRecordCount int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM processed_files
		WHERE source_path IS NULL
	`).Scan(&oldRecordCount)

	if err != nil {
		return err
	}

	if oldRecordCount > 0 {
		_, err := s.db.Exec(`DELETE FROM processed_files WHERE source_path IS NULL`)
		if err != nil {
			return fmt.Errorf("failed to clear old data: %w", err)
		}
	}
	return nil
}

func buildWhereClause(status, format string) (string, []interface{}) {
	var whereConditions []string
	var args []interface{}

	if status != "" {
		whereConditions = append(whereConditions, "status = ?")
		args = append(args, status)
	}

	if format != "" {
		whereConditions = append(whereConditions, "format = ?")
		args = append(args, format)
	}

	whereClause := ""
	if len(whereConditions) > 0 {
		whereClause = "WHERE " + strings.Join(whereConditions, " AND ")
	}

	return whereClause, args
}

func (s *SQLiteStorage) getTotalCount(whereClause string, args []interface{}) (int64, error) {
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM processed_files %s", whereClause)
	var total int64
	if err := s.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("failed to get total count: %w", err)
	}
	return total, nil
}

func (s *SQLiteStorage) queryFiles(whereClause string, args []interface{}, limit, offset int) ([]FileRecord, error) {
	query := fmt.Sprintf(`
		SELECT id, source_path, source_hash, source_size, source_mtime,
			   output_path, output_size, format, status, error_message,
			   processed_at, updated_at
		FROM processed_files %s
		ORDER BY processed_at DESC
		LIMIT ? OFFSET ?
	`, whereClause)

	queryArgs := append(args, limit, offset)

	rows, err := s.db.Query(query, queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to query files: %w", err)
	}
	defer rows.Close()

	var files []FileRecord
	for rows.Next() {
		var file FileRecord
		var errorMsg sql.NullString

		err := rows.Scan(
			&file.ID, &file.SourcePath, &file.SourceHash, &file.SourceSize, &file.SourceMtime,
			&file.OutputPath, &file.OutputSize, &file.Format, &file.Status, &errorMsg,
			&file.ProcessedAt, &file.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan file record: %w", err)
		}

		if errorMsg.Valid {
			file.ErrorMsg = errorMsg.String
		}

		files = append(files, file)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return files, nil
}

func (s *SQLiteStorage) getOverallStats(stats *DatabaseStats) error {
	query := `
		SELECT
			COUNT(*) as total,
			COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0) as completed,
			COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0) as failed,
			COALESCE(SUM(CASE WHEN status = 'processing' THEN 1 ELSE 0 END), 0) as processing,
			COALESCE(SUM(source_size), 0) as total_input,
			COALESCE(SUM(CASE WHEN status = 'completed' THEN output_size ELSE 0 END), 0) as total_output
		FROM processed_files
	`

	err := s.db.QueryRow(query).Scan(
		&stats.TotalFiles, &stats.CompletedFiles, &stats.FailedFiles,
		&stats.ProcessingFiles, &stats.TotalInputSize, &stats.TotalOutputSize,
	)
	if err != nil {
		return fmt.Errorf("failed to get overall stats: %w", err)
	}
	return nil
}

func (s *SQLiteStorage) getFormatStats(stats *DatabaseStats) error {
	formatQuery := `
		SELECT format, COUNT(*), COALESCE(SUM(source_size), 0), COALESCE(SUM(output_size), 0)
		FROM processed_files
		WHERE format != 'unknown'
		GROUP BY format
	`

	rows, err := s.db.Query(formatQuery)
	if err != nil {
		return fmt.Errorf("failed to get format stats: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var format string
		var formatStat FormatStats

		err := rows.Scan(&format, &formatStat.Count, &formatStat.InputSize, &formatStat.OutputSize)
		if err != nil {
			return fmt.Errorf("failed to scan format stats: %w", err)
		}

		stats.ByFormat[format] = formatStat
	}
	return nil
}

func (s *SQLiteStorage) getStatusStats(stats *DatabaseStats) error {
	statusQuery := `
		SELECT status, COUNT(*)
		FROM processed_files
		GROUP BY status
	`

	rows, err := s.db.Query(statusQuery)
	if err != nil {
		return fmt.Errorf("failed to get status stats: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int64

		err := rows.Scan(&status, &count)
		if err != nil {
			return fmt.Errorf("failed to scan status stats: %w", err)
		}

		stats.ByStatus[status] = count
	}
	return nil
}

func (s *SQLiteStorage) clearAllRecords() (int64, error) {
	result, err := s.db.Exec("DELETE FROM processed_files")
	if err != nil {
		return 0, fmt.Errorf("failed to clear all records: %w", err)
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get affected rows: %w", err)
	}

	return deleted, nil
}

func (s *SQLiteStorage) clearFilteredRecords(status, format string) (int64, error) {
	var whereConditions []string
	var args []interface{}

	if status != "" {
		whereConditions = append(whereConditions, "status = ?")
		args = append(args, status)
	}

	if format != "" {
		whereConditions = append(whereConditions, "format = ?")
		args = append(args, format)
	}

	if len(whereConditions) == 0 {
		return 0, fmt.Errorf("no filters specified for selective deletion")
	}

	whereClause := "WHERE " + strings.Join(whereConditions, " AND ")
	query := fmt.Sprintf("DELETE FROM processed_files %s", whereClause)

	result, err := s.db.Exec(query, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to clear filtered records: %w", err)
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get affected rows: %w", err)
	}

	return deleted, nil
}
