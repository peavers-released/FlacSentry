package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chris/audio-transcoder/internal/api"
	"github.com/chris/audio-transcoder/internal/config"
	"github.com/chris/audio-transcoder/internal/logger"
	"github.com/chris/audio-transcoder/internal/transcoder"
	"github.com/chris/audio-transcoder/pkg/ffmpeg"
	"github.com/spf13/pflag"
	"go.uber.org/zap"
)

var (
	version   = "dev"
	commit    = "unknown"
	buildDate = "unknown"
)

func handleVersionFlag() bool {
	showVersion := pflag.Bool("version", false, "Show version information")
	pflag.Parse()

	if *showVersion {
		fmt.Printf("Audio Transcoder\n")
		fmt.Printf("Version: %s\n", version)
		fmt.Printf("Commit: %s\n", commit)
		fmt.Printf("Build Date: %s\n", buildDate)
		return true
	}
	return false
}

func initializeLogger(cfg *config.Config) (logger.Logger, error) {
	development := cfg.LogLevel == "DEBUG"
	return logger.New(cfg.LogLevel, development)
}

func verifyFFmpeg(log logger.Logger) error {
	converter := ffmpeg.New(log.With(zap.String("component", "ffmpeg")))
	if !converter.IsInstalled() {
		return fmt.Errorf("FFmpeg is not installed or not in PATH")
	}
	return nil
}

func setupHTTPServer(cfg *config.Config, t *transcoder.Transcoder, log logger.Logger) *http.Server {
	apiHandler := api.New(t, log)
	mux := http.NewServeMux()
	apiHandler.RegisterRoutes(mux)

	return &http.Server{
		Addr:         ":" + cfg.APIPort,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

func startHTTPServer(server *http.Server, log logger.Logger) {
	log.Info("Starting HTTP server", zap.String("addr", server.Addr))
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()
}

func startTranscoder(ctx context.Context, t *transcoder.Transcoder) <-chan error {
	errChan := make(chan error, 1)
	go func() {
		errChan <- t.Run(ctx)
	}()
	return errChan
}

func waitForShutdown(ctx context.Context, cancel context.CancelFunc, server *http.Server, sigChan <-chan os.Signal, errChan <-chan error, log logger.Logger) error {
	select {
	case sig := <-sigChan:
		log.Info("Received shutdown signal", zap.String("signal", sig.String()))

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error("Failed to gracefully shutdown HTTP server", zap.Error(err))
		}

		cancel()
		<-errChan
	case err := <-errChan:
		if err != nil {
			log.Error("Transcoder error", zap.Error(err))
			return err
		}
	}
	return nil
}

func main() {
	if handleVersionFlag() {
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	log, err := initializeLogger(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting Audio Transcoder",
		zap.String("version", version),
		zap.String("commit", commit),
		zap.String("build_date", buildDate),
	)

	if err := verifyFFmpeg(log); err != nil {
		log.Fatal("FFmpeg verification failed", zap.Error(err))
	}

	t, err := transcoder.New(cfg, log)
	if err != nil {
		log.Fatal("Failed to initialize transcoder", zap.Error(err))
	}

	server := setupHTTPServer(cfg, t, log)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	startHTTPServer(server, log)

	errChan := startTranscoder(ctx, t)

	if err := waitForShutdown(ctx, cancel, server, sigChan, errChan, log); err != nil {
		os.Exit(1)
	}

	log.Info("Audio Transcoder stopped")
}
