package config

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type Config struct {
	InputDir            string        `mapstructure:"input_dir"`
	OutputDir           string        `mapstructure:"output_dir"`
	DBFile              string        `mapstructure:"db_file"`
	APIPort             string        `mapstructure:"api_port"`
	PollInterval        time.Duration `mapstructure:"poll_interval"`
	MaxConcurrentJobs   int           `mapstructure:"max_concurrent_jobs"`
	LogLevel            string        `mapstructure:"log_level"`
	PreservePermissions bool          `mapstructure:"preserve_permissions"`
	CleanupFailedFiles  bool          `mapstructure:"cleanup_failed_files"`
	SupportedFormats    []string      `mapstructure:"supported_formats"`
	TargetFormat        string        `mapstructure:"target_format"`
	TargetExtension     string        `mapstructure:"target_extension"`
	ForceReprocess      bool          `mapstructure:"force_reprocess"`
}

func Load() (*Config, error) {
	cfg := &Config{}

	viper.SetDefault("input_dir", "/input")
	viper.SetDefault("output_dir", "/output")
	viper.SetDefault("db_file", "/app/state/transcoder.db")
	viper.SetDefault("api_port", "8080")
	viper.SetDefault("poll_interval", 30*time.Second)
	viper.SetDefault("max_concurrent_jobs", runtime.NumCPU())
	viper.SetDefault("log_level", "INFO")
	viper.SetDefault("preserve_permissions", true)
	viper.SetDefault("cleanup_failed_files", true)
	viper.SetDefault("supported_formats", []string{"flac", "mp3", "wav", "ape", "wv", "ogg", "opus", "aac"})
	viper.SetDefault("target_format", "alac")
	viper.SetDefault("target_extension", "m4a")
	viper.SetDefault("force_reprocess", false)

	pflag.String("input-dir", "", "Input directory containing audio files")
	pflag.String("output-dir", "", "Output directory for converted files")
	pflag.String("db-file", "", "Database file for tracking (SQLite)")
	pflag.String("api-port", "", "API server port")
	pflag.Duration("poll-interval", 0, "Interval between directory scans")
	pflag.Int("max-concurrent-jobs", 0, "Maximum concurrent conversion jobs")
	pflag.String("log-level", "", "Log level (DEBUG, INFO, WARN, ERROR)")
	pflag.Bool("preserve-permissions", false, "Preserve file permissions and timestamps")
	pflag.Bool("cleanup-failed", false, "Remove failed conversion attempts")
	pflag.StringSlice("formats", nil, "Supported audio formats")
	pflag.String("target-format", "", "Target audio format")
	pflag.String("target-ext", "", "Target file extension")
	pflag.Bool("force", false, "Force reprocess all files")
	pflag.Parse()

	if err := viper.BindPFlags(pflag.CommandLine); err != nil {
		return nil, fmt.Errorf("failed to bind flags: %w", err)
	}

	viper.SetEnvPrefix("")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))

	viper.SetConfigName("audio-transcoder")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/audio-transcoder/")
	viper.AddConfigPath("$HOME/.audio-transcoder")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file %s: %w", viper.ConfigFileUsed(), err)
		}
	}

	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if formats := viper.GetString("SUPPORTED_FORMATS"); formats != "" {
		cfg.SupportedFormats = strings.Split(formats, ",")
		for i := range cfg.SupportedFormats {
			cfg.SupportedFormats[i] = strings.TrimSpace(cfg.SupportedFormats[i])
		}
	}

	if pollIntervalStr := viper.GetString("POLL_INTERVAL"); pollIntervalStr != "" {
		if pollInterval, err := time.ParseDuration(pollIntervalStr); err == nil {
			cfg.PollInterval = pollInterval
		} else if pollIntervalInt := viper.GetInt("POLL_INTERVAL"); pollIntervalInt > 0 {
			cfg.PollInterval = time.Duration(pollIntervalInt) * time.Second
		}
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.InputDir == "" {
		return fmt.Errorf("input directory is required")
	}
	if c.OutputDir == "" {
		return fmt.Errorf("output directory is required")
	}
	if len(c.SupportedFormats) == 0 {
		return fmt.Errorf("at least one supported format is required")
	}
	if c.TargetFormat == "" {
		return fmt.Errorf("target format is required")
	}
	if c.TargetExtension == "" {
		return fmt.Errorf("target extension is required")
	}
	if c.MaxConcurrentJobs <= 0 {
		c.MaxConcurrentJobs = runtime.NumCPU()
	}
	if c.PollInterval <= 0 {
		return fmt.Errorf("poll interval must be positive")
	}
	return nil
}

func (c *Config) GetCodec() string {
	switch c.TargetFormat {
	case "alac":
		return "alac"
	case "aac":
		return "aac"
	case "mp3":
		return "libmp3lame"
	case "opus":
		return "libopus"
	case "vorbis", "ogg":
		return "libvorbis"
	case "flac":
		return "flac"
	default:
		return "copy"
	}
}
