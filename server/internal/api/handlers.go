package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chris/audio-transcoder/internal/logger"
	"github.com/chris/audio-transcoder/internal/storage"
	"github.com/chris/audio-transcoder/internal/transcoder"
	"go.uber.org/zap"
)

type Handler struct {
	transcoder *transcoder.Transcoder
	logger     logger.Logger
}

func New(t *transcoder.Transcoder, log logger.Logger) *Handler {
	return &Handler{
		transcoder: t,
		logger:     log,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	h.registerStatusEndpoints(mux)
	h.registerDatabaseEndpoints(mux)
	mux.Handle("/", http.FileServer(http.Dir("./webapp")))
}

func (h *Handler) registerStatusEndpoints(mux *http.ServeMux) {
	mux.HandleFunc("/api/status", h.handleStatus)
	mux.HandleFunc("/api/jobs", h.handleJobs)
	mux.HandleFunc("/api/scan", h.handleScan)
	mux.HandleFunc("/api/pause", h.handlePause)
}

func (h *Handler) registerDatabaseEndpoints(mux *http.ServeMux) {
	mux.HandleFunc("/api/database/files", h.handleDatabaseFiles)
	mux.HandleFunc("/api/database/stats", h.handleDatabaseStats)
	mux.HandleFunc("/api/database/clear", h.handleDatabaseClear)
	mux.HandleFunc("/api/database/export", h.handleDatabaseExport)
}

type StatusResponse struct {
	Status         string `json:"status"`
	FilesProcessed int64  `json:"filesProcessed"`
	FilesInQueue   int64  `json:"filesInQueue"`
	ActiveJobs     int    `json:"activeJobs"`
	SpaceSaved     int64  `json:"spaceSaved"`
	UptimeSeconds  int64  `json:"uptimeSeconds"`
}

type JobResponse struct {
	ID             string `json:"id"`
	FileName       string `json:"fileName"`
	Status         string `json:"status"`
	Progress       int    `json:"progress,omitempty"`
	ProcessingTime int64  `json:"processingTime,omitempty"`
	InputSize      int64  `json:"inputSize"`
	OutputSize     int64  `json:"outputSize"`
	Error          string `json:"error,omitempty"`
}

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

type DatabaseStatsResponse struct {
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

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := h.transcoder.GetStats()
	uptime := time.Since(stats.StartTime)

	response := StatusResponse{
		Status:         "online",
		FilesProcessed: stats.FilesProcessed.Load(),
		FilesInQueue:   0,
		ActiveJobs:     0,
		SpaceSaved:     stats.BytesInput.Load() - stats.BytesOutput.Load(),
		UptimeSeconds:  int64(uptime.Seconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) handleJobs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getJobs(w, r)
	case http.MethodDelete:
		h.clearJobs(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	go h.transcoder.ScanNow()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "scan_initiated",
	})
}

func (h *Handler) handlePause(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	h.transcoder.TogglePause()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{
		"paused": h.transcoder.IsPaused(),
	})
}

func (h *Handler) handleDatabaseFiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	params := parseDatabaseQueryParams(r)

	files, total, err := h.transcoder.GetDatabaseFiles(params.limit, params.offset, params.status, params.format)
	if err != nil {
		h.logger.Error("Failed to get database files", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if files == nil {
		files = []storage.FileRecord{}
	}

	response := map[string]interface{}{
		"files":  files,
		"total":  total,
		"limit":  params.limit,
		"offset": params.offset,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) handleDatabaseStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats, err := h.transcoder.GetDatabaseStats()
	if err != nil {
		h.logger.Error("Failed to get database stats", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (h *Handler) handleDatabaseClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	clearParams := parseClearParams(r)

	if !clearParams.all && clearParams.status == "" && clearParams.format == "" {
		http.Error(w, "Must specify 'all=true' or provide status/format filters", http.StatusBadRequest)
		return
	}

	deleted, err := h.transcoder.ClearDatabaseRecords(clearParams.all, clearParams.status, clearParams.format)
	if err != nil {
		h.logger.Error("Failed to clear database", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	h.logDatabaseClear(deleted, clearParams)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"deleted": deleted,
		"status":  clearParams.status,
		"format":  clearParams.format,
		"all":     clearParams.all,
	})
}

func (h *Handler) handleDatabaseExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	exportFormat := r.URL.Query().Get("format")
	if exportFormat == "" {
		exportFormat = "json"
	}

	if exportFormat != "json" && exportFormat != "csv" {
		http.Error(w, "Invalid format. Use 'json' or 'csv'", http.StatusBadRequest)
		return
	}

	files, _, err := h.transcoder.GetDatabaseFiles(10000, 0, "", "")
	if err != nil {
		h.logger.Error("Failed to get files for export", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	filename := "transcoder_export_" + time.Now().Format("20060102_150405")

	if exportFormat == "json" {
		h.exportAsJSON(w, files, filename)
	} else {
		h.exportAsCSV(w, files, filename)
	}
}

type queryParams struct {
	limit  int
	offset int
	status string
	format string
}

func parseDatabaseQueryParams(r *http.Request) queryParams {
	params := queryParams{
		limit:  100,
		offset: 0,
		status: r.URL.Query().Get("status"),
		format: r.URL.Query().Get("format"),
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			params.limit = l
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			params.offset = o
		}
	}

	return params
}

type clearParams struct {
	all    bool
	status string
	format string
}

func parseClearParams(r *http.Request) clearParams {
	return clearParams{
		all:    r.URL.Query().Get("all") == "true",
		status: r.URL.Query().Get("status"),
		format: r.URL.Query().Get("format"),
	}
}

func (h *Handler) getJobs(w http.ResponseWriter, r *http.Request) {
	jobs := h.transcoder.GetRecentJobs(10)

	var response []JobResponse
	for _, job := range jobs {
		response = append(response, JobResponse{
			ID:             job.ID,
			FileName:       job.FileName,
			Status:         job.Status,
			Progress:       job.Progress,
			ProcessingTime: job.ProcessingTime,
			InputSize:      job.InputSize,
			OutputSize:     job.OutputSize,
			Error:          job.Error,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) clearJobs(w http.ResponseWriter, r *http.Request) {
	if err := h.transcoder.ClearCompletedJobs(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) logDatabaseClear(deleted int64, params clearParams) {
	h.logger.Info("Database records cleared",
		zap.Int64("deleted", deleted),
		zap.String("status", params.status),
		zap.String("format", params.format),
		zap.Bool("all", params.all),
	)
}

func (h *Handler) exportAsJSON(w http.ResponseWriter, files []storage.FileRecord, filename string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+".json\"")
	json.NewEncoder(w).Encode(files)
}

func (h *Handler) exportAsCSV(w http.ResponseWriter, files []storage.FileRecord, filename string) {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+".csv\"")

	header := "ID,SourcePath,SourceHash,SourceSize,SourceMtime,OutputPath,OutputSize,Format,Status,ErrorMessage,ProcessedAt,UpdatedAt\n"
	w.Write([]byte(header))

	for _, file := range files {
		row := fmt.Sprintf("%d,\"%s\",\"%s\",%d,%d,\"%s\",%d,\"%s\",\"%s\",\"%s\",\"%s\",\"%s\"\n",
			file.ID,
			strings.ReplaceAll(file.SourcePath, "\"", "\"\""),
			file.SourceHash,
			file.SourceSize,
			file.SourceMtime,
			strings.ReplaceAll(file.OutputPath, "\"", "\"\""),
			file.OutputSize,
			file.Format,
			file.Status,
			strings.ReplaceAll(file.ErrorMsg, "\"", "\"\""),
			file.ProcessedAt.Format(time.RFC3339),
			file.UpdatedAt.Format(time.RFC3339),
		)
		w.Write([]byte(row))
	}
}
