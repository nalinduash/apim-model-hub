/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/wso2/modelhub/internal/config"
	"github.com/wso2/modelhub/internal/db"
	httpPkg "github.com/wso2/modelhub/internal/http"
	"github.com/wso2/modelhub/internal/logging"
	"github.com/wso2/modelhub/internal/provider"
	"github.com/wso2/modelhub/internal/sync"
	"github.com/wso2/modelhub/internal/url"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger, err := logging.NewLogger(cfg.Logging.Level, cfg.Logging.Format)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Close()

	logger.Info("Starting Model Hub Backend",
		zap.String("version", "1.0.0"),
		zap.String("env", cfg.Server.GinMode),
	)

	// Initialize database
	database, err := db.NewDB(&cfg.Database, logger)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer func() { _ = database.Close() }()

	// Initialize repository
	providerRepo := provider.NewSQLCRepository(database)

	// Initialize URL service
	urlService := url.NewService(&cfg.Storage)

	// Initialize services
	providerService := provider.NewService(providerRepo, logger, urlService, cfg)

	// Initialize Azure storage
	azureStorage, err := sync.NewAzureStorage(cfg, logger)
	if err != nil {
		logger.Fatal("Failed to initialize Azure storage", zap.Error(err))
	}

	syncService := sync.NewService(logger, azureStorage, providerService)

	// Initialize cleanup queue for document version management
	sync.InitializeCleanupQueue(logger, azureStorage)

	// Setup HTTP router
	router := httpPkg.SetupRouter(cfg, providerService, syncService, logger)

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("HTTP server starting", zap.String("address", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	logger.Info("Model Hub Backend is ready to handle requests")

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Shutdown cleanup queue first
	if cleanupQueue := sync.GetCleanupQueue(); cleanupQueue != nil {
		cleanupQueue.Shutdown()
	}

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited gracefully")
}
