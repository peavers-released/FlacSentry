package ffmpeg

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/chris/audio-transcoder/internal/logger"
	"go.uber.org/zap"
)

type Converter interface {
	Convert(ctx context.Context, source, destination, codec string) (int64, error)
	GetMetadata(ctx context.Context, source string) (*Metadata, error)
	IsInstalled() bool
}

type Metadata struct {
	Duration   time.Duration
	Bitrate    int64
	SampleRate int
	Channels   int
	Codec      string
	Format     string
	FileSize   int64
}

type ffmpegConverter struct {
	logger logger.Logger
}

func New(log logger.Logger) Converter {
	return &ffmpegConverter{
		logger: log,
	}
}

func (f *ffmpegConverter) IsInstalled() bool {
	cmd := exec.Command("ffmpeg", "-version")
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

func (f *ffmpegConverter) Convert(ctx context.Context, source, destination, codec string) (int64, error) {
	if err := validatePaths(source, destination); err != nil {
		return 0, err
	}

	sourceInfo, err := os.Stat(source)
	if err != nil {
		return 0, fmt.Errorf("source file not accessible: %w", err)
	}

	tempFile := createTempFileName(destination)

	args := buildFFmpegArgs(source, codec, tempFile)
	args = f.addCodecQualitySettings(args, codec)

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	f.logConversionStart(source, destination, tempFile, codec, sourceInfo.Size(), args)

	startTime := time.Now()
	if err := cmd.Run(); err != nil {
		return 0, f.handleConversionError(ctx, err, tempFile, &stderr)
	}

	duration := time.Since(startTime)

	outputInfo, err := verifyOutput(tempFile)
	if err != nil {
		return 0, err
	}

	if err := moveToDestination(tempFile, destination, f.copyFile); err != nil {
		return 0, err
	}

	f.logConversionComplete(source, duration, outputInfo.Size(), sourceInfo.Size())

	return outputInfo.Size(), nil
}

func (f *ffmpegConverter) GetMetadata(ctx context.Context, source string) (*Metadata, error) {
	cmd := exec.CommandContext(ctx, "ffprobe",
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		source,
	)

	_, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get metadata: %w", err)
	}

	info, err := os.Stat(source)
	if err != nil {
		return nil, err
	}

	return &Metadata{
		FileSize: info.Size(),
		Format:   filepath.Ext(source),
	}, nil
}

func (f *ffmpegConverter) addCodecQualitySettings(args []string, codec string) []string {
	switch codec {
	case "libmp3lame":
		args = append(args[:len(args)-1], "-q:a", "2", args[len(args)-1])
	case "aac":
		args = append(args[:len(args)-1], "-b:a", "256k", args[len(args)-1])
	case "libopus":
		args = append(args[:len(args)-1], "-b:a", "128k", args[len(args)-1])
	case "libvorbis":
		args = append(args[:len(args)-1], "-q:a", "6", args[len(args)-1])
	case "flac":
		args = append(args[:len(args)-1], "-compression_level", "8", args[len(args)-1])
	case "alac":
		break
	}
	return args
}

func (f *ffmpegConverter) copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	if _, err := destFile.ReadFrom(sourceFile); err != nil {
		return err
	}

	return destFile.Sync()
}

func validatePaths(source, destination string) error {
	if source == "" || destination == "" {
		return fmt.Errorf("source and destination paths are required")
	}
	return nil
}

func createTempFileName(destination string) string {
	ext := filepath.Ext(destination)
	return destination[:len(destination)-len(ext)] + ".tmp" + ext
}

func buildFFmpegArgs(source, codec, tempFile string) []string {
	return []string{
		"-i", source,
		"-vn",
		"-acodec", codec,
		"-map_metadata", "0",
		"-y",
		"-loglevel", "warning",
		tempFile,
	}
}

func (f *ffmpegConverter) logConversionStart(source, destination, tempFile, codec string, sourceSize int64, args []string) {
	f.logger.Debug("Starting conversion",
		zap.String("source", filepath.Base(source)),
		zap.String("destination", destination),
		zap.String("tempFile", tempFile),
		zap.String("codec", codec),
		zap.Int64("source_size", sourceSize),
		zap.Strings("ffmpeg_args", args),
	)
}

func (f *ffmpegConverter) handleConversionError(ctx context.Context, err error, tempFile string, stderr *bytes.Buffer) error {
	os.Remove(tempFile)

	if ctx.Err() != nil {
		return fmt.Errorf("conversion canceled: %w", ctx.Err())
	}

	errMsg := stderr.String()
	if errMsg != "" {
		lines := strings.Split(errMsg, "\n")
		for i := len(lines) - 1; i >= 0; i-- {
			if strings.TrimSpace(lines[i]) != "" {
				return fmt.Errorf("ffmpeg error: %s", lines[i])
			}
		}
	}

	return fmt.Errorf("conversion failed: %w", err)
}

func verifyOutput(tempFile string) (os.FileInfo, error) {
	outputInfo, err := os.Stat(tempFile)
	if err != nil {
		return nil, fmt.Errorf("output file not created: %w", err)
	}

	if outputInfo.Size() < 1024 {
		os.Remove(tempFile)
		return nil, fmt.Errorf("output file too small (%d bytes), conversion likely failed", outputInfo.Size())
	}

	return outputInfo, nil
}

func moveToDestination(tempFile, destination string, copyFunc func(string, string) error) error {
	if err := os.Rename(tempFile, destination); err != nil {
		if err := copyFunc(tempFile, destination); err != nil {
			os.Remove(tempFile)
			return fmt.Errorf("failed to move output file: %w", err)
		}
		os.Remove(tempFile)
	}
	return nil
}

func (f *ffmpegConverter) logConversionComplete(source string, duration time.Duration, outputSize, sourceSize int64) {
	f.logger.Debug("Conversion complete",
		zap.String("file", filepath.Base(source)),
		zap.Duration("duration", duration),
		zap.Int64("output_size", outputSize),
		zap.Float64("compression_ratio", float64(outputSize)/float64(sourceSize)),
	)
}
