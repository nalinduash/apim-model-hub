/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/errs"
)

// Config holds all application configuration
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	CORS     CORSConfig
	Logging  LoggingConfig
	Storage  StorageConfig
	Provider ProviderConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Host            string
	Port            int
	GinMode         string
	ReadTimeout     int // in seconds
	WriteTimeout    int // in seconds
	IdleTimeout     int // in seconds
	ShutdownTimeout int // in seconds
}

// DatabaseConfig holds database-related configuration
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
	MaxConns int
	MinConns int
}

// CORSConfig holds CORS-related configuration
type CORSConfig struct {
	AllowOrigins []string
	MaxAge       int // in hours
}

// LoggingConfig holds logging-related configuration
func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode)
}

// LoggingConfig holds logging-related configuration
type LoggingConfig struct {
	Level  string
	Format string // json, console
}

// StorageConfig holds Azure storage-related configuration
type StorageConfig struct {
	AccountName   string
	AccountKey    string
	ContainerName string
	BasePath      string
	RetryAttempts int
	RetryDelay    int // in seconds
}

// ProviderConfig holds provider-related configuration
type ProviderConfig struct {
	ProviderResolveMaxBatchSize int
	HTTPTimeout                 int      // in seconds
	SyncTimeout                 int      // in seconds
	MaxConcurrentUploads        int      // max concurrent upload operations
	AdditionalCategories        []string // additional categories from environment
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Try to load .env file, but don't fail if it doesn't exist
	_ = godotenv.Load()

	cfg := &Config{
		Server: ServerConfig{
			Host:            getEnv("SERVER_HOST", "0.0.0.0"),
			Port:            getEnvAsInt("SERVER_PORT", constants.DefaultServerPort),
			GinMode:         getEnv("GIN_MODE", "release"),
			ReadTimeout:     getEnvAsInt("SERVER_READ_TIMEOUT", constants.DefaultServerReadTimeout),
			WriteTimeout:    getEnvAsInt("SERVER_WRITE_TIMEOUT", constants.DefaultServerWriteTimeout),
			IdleTimeout:     getEnvAsInt("SERVER_IDLE_TIMEOUT", constants.DefaultServerIdleTimeout),
			ShutdownTimeout: getEnvAsInt("SERVER_SHUTDOWN_TIMEOUT", constants.DefaultServerShutdownTimeout),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvAsInt("DB_PORT", constants.DefaultDatabasePort),
			User:     getEnv("DB_USER", "modelhub"),
			Password: getEnv("DB_PASSWORD", "modelhub"),
			Name:     getEnv("DB_NAME", "modelhub"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
			MaxConns: getEnvAsInt("DB_MAX_CONNS", constants.DefaultDatabaseMaxConns),
			MinConns: getEnvAsInt("DB_MIN_CONNS", constants.DefaultDatabaseMinConns),
		},
		CORS: CORSConfig{
			AllowOrigins: parseAllowOrigins(getEnv("CORS_ALLOWED_ORIGINS", "*")),
			MaxAge:       getEnvAsInt("CORS_MAX_AGE_HOURS", constants.DefaultCORSMaxAgeHours),
		},
		Logging: LoggingConfig{
			Level:  getEnv("LOG_LEVEL", "debug"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
		Storage: StorageConfig{
			AccountName:   getEnv("AZURE_STORAGE_ACCOUNT_NAME", ""),
			AccountKey:    getEnv("AZURE_STORAGE_ACCOUNT_KEY", ""),
			ContainerName: getEnv("AZURE_STORAGE_CONTAINER_NAME", ""),
			BasePath:      getEnv("PROVIDER_BASE_PATH", "providers"),
			RetryAttempts: getEnvAsInt("AZURE_STORAGE_RETRY_ATTEMPTS", constants.DefaultStorageRetryAttempts),
			RetryDelay:    getEnvAsInt("AZURE_STORAGE_RETRY_DELAY", constants.DefaultStorageRetryDelay),
		},
		Provider: ProviderConfig{
			ProviderResolveMaxBatchSize: getEnvAsInt("PROVIDER_RESOLVE_MAX_BATCH_SIZE", constants.MaxProviderResolveBatchSize),
			HTTPTimeout:                 getEnvAsInt("PROVIDER_HTTP_TIMEOUT", constants.DefaultProviderHTTPTimeout),
			SyncTimeout:                 getEnvAsInt("PROVIDER_SYNC_TIMEOUT", constants.DefaultProviderSyncTimeout),
			MaxConcurrentUploads:        getEnvAsInt("PROVIDER_MAX_CONCURRENT_UPLOADS", constants.DefaultProviderMaxConcurrentUpload),
			AdditionalCategories:        parseCommaSeparated(getEnv("ADDITIONAL_PROVIDER_CATEGORIES", "")),
		},
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// Validate validates the configuration values
func (c *Config) Validate() *errs.AppError {
	// Validate server configuration
	if c.Server.Port < constants.MinPortNumber || c.Server.Port > constants.MaxPortNumber {
		return errs.NewValidationError("invalid server port", map[string]any{
			"port":     c.Server.Port,
			"min_port": constants.MinPortNumber,
			"max_port": constants.MaxPortNumber,
		})
	}

	validGinModes := map[string]bool{"debug": true, "release": true, "test": true}
	if !validGinModes[c.Server.GinMode] {
		return errs.NewValidationError("invalid gin mode", map[string]any{
			"gin_mode":    c.Server.GinMode,
			"valid_modes": []string{"debug", "release", "test"},
		})
	}
	if c.Server.ReadTimeout <= 0 {
		return errs.NewValidationError("read timeout must be positive", map[string]any{
			"read_timeout": c.Server.ReadTimeout,
		})
	}
	if c.Server.WriteTimeout <= 0 {
		return errs.NewValidationError("write timeout must be positive", map[string]any{
			"write_timeout": c.Server.WriteTimeout,
		})
	}
	if c.Server.IdleTimeout <= 0 {
		return errs.NewValidationError("idle timeout must be positive", map[string]any{
			"idle_timeout": c.Server.IdleTimeout,
		})
	}
	if c.Server.ShutdownTimeout <= 0 {
		return errs.NewValidationError("shutdown timeout must be positive", map[string]any{
			"shutdown_timeout": c.Server.ShutdownTimeout,
		})
	}

	// Validate CORS configuration
	if c.CORS.MaxAge < 0 {
		return errs.NewValidationError("CORS max age must be non-negative", map[string]any{
			"max_age": c.CORS.MaxAge,
		})
	}

	// Validate database configuration
	if c.Database.Host == "" {
		return errs.NewValidationError("database host is required", nil)
	}
	if c.Database.Port < constants.MinPortNumber || c.Database.Port > constants.MaxPortNumber {
		return errs.NewValidationError("invalid database port", map[string]any{
			"port":     c.Database.Port,
			"min_port": constants.MinPortNumber,
			"max_port": constants.MaxPortNumber,
		})
	}
	if c.Database.User == "" {
		return errs.NewValidationError("database user is required", nil)
	}
	if c.Database.Name == "" {
		return errs.NewValidationError("database name is required", nil)
	}
	validSSLModes := map[string]bool{"disable": true, "require": true, "verify-ca": true, "verify-full": true}
	if !validSSLModes[c.Database.SSLMode] {
		return errs.NewValidationError("invalid SSL mode", map[string]any{
			"ssl_mode":    c.Database.SSLMode,
			"valid_modes": []string{"disable", "require", "verify-ca", "verify-full"},
		})
	}
	if c.Database.MaxConns < constants.MinDatabaseConnections {
		return errs.NewValidationError("invalid max connections", map[string]any{
			"max_conns": c.Database.MaxConns,
			"min_conns": constants.MinDatabaseConnections,
		})
	}
	if c.Database.MinConns < 0 {
		return errs.NewValidationError("invalid min connections", map[string]any{
			"min_conns": c.Database.MinConns,
		})
	}
	if c.Database.MinConns > c.Database.MaxConns {
		return errs.NewValidationError("min connections cannot be greater than max connections", map[string]any{
			"min_conns": c.Database.MinConns,
			"max_conns": c.Database.MaxConns,
		})
	}

	// Validate logging configuration
	validLogLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLogLevels[c.Logging.Level] {
		return errs.NewValidationError("invalid log level", map[string]any{
			"log_level":    c.Logging.Level,
			"valid_levels": []string{"debug", "info", "warn", "error"},
		})
	}

	validLogFormats := map[string]bool{"json": true, "console": true}
	if !validLogFormats[c.Logging.Format] {
		return errs.NewValidationError("invalid log format", map[string]any{
			"log_format":    c.Logging.Format,
			"valid_formats": []string{"json", "console"},
		})
	}

	// Validate storage configuration
	if c.Storage.AccountName == "" {
		return errs.NewValidationError("azure storage account name is required", nil)
	}
	if c.Storage.ContainerName == "" {
		return errs.NewValidationError("azure storage container name is required", nil)
	}
	if c.Storage.BasePath == "" {
		return errs.NewValidationError("provider base path is required", nil)
	}
	if c.Storage.RetryAttempts < 0 {
		return errs.NewValidationError("retry attempts must be non-negative", map[string]any{
			"retry_attempts": c.Storage.RetryAttempts,
		})
	}
	if c.Storage.RetryDelay <= 0 {
		return errs.NewValidationError("retry delay must be positive", map[string]any{
			"retry_delay": c.Storage.RetryDelay,
		})
	}

	// Validate provider configuration
	if c.Provider.ProviderResolveMaxBatchSize <= 0 || c.Provider.ProviderResolveMaxBatchSize > constants.MaxProviderResolveBatchSize {
		return errs.NewValidationError("invalid provider resolve max batch size", map[string]any{
			"batch_size": c.Provider.ProviderResolveMaxBatchSize,
			"min_size":   constants.MinPageNumber,
			"max_size":   constants.MaxProviderResolveBatchSize,
		})
	}
	if c.Provider.HTTPTimeout <= 0 {
		return errs.NewValidationError("HTTP timeout must be positive", map[string]any{
			"http_timeout": c.Provider.HTTPTimeout,
		})
	}
	if c.Provider.SyncTimeout <= 0 {
		return errs.NewValidationError("sync timeout must be positive", map[string]any{
			"sync_timeout": c.Provider.SyncTimeout,
		})
	}

	// Validate additional categories
	for _, category := range c.Provider.AdditionalCategories {
		if strings.TrimSpace(category) == "" {
			return errs.NewValidationError("additional provider categories cannot be empty or whitespace", nil)
		}
	}

	return nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsInt gets an environment variable as an integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// parseAllowOrigins parses CORS allowed origins from environment variable
func parseAllowOrigins(originsStr string) []string {
	if originsStr == "" || originsStr == "*" {
		return []string{"*"} // Allow all origins by default
	}

	return splitAndTrim(originsStr)
}

// parseCommaSeparated parses a comma-separated string into a slice of strings
func parseCommaSeparated(value string) []string {
	if value == "" {
		return []string{}
	}

	return splitAndTrim(value)
}

// splitAndTrim splits a string by comma and trims spaces from each part
func splitAndTrim(value string) []string {
	parts := strings.Split(value, ",")
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}
	return parts
}
