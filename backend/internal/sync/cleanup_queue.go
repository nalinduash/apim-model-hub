/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package sync

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/logging"
)

// CleanupTask represents a cleanup task for old document versions
type CleanupTask struct {
	ProviderName        string
	Version             string
	CommittedDocVersion int32
	GracePeriod         time.Duration
}

// CleanupQueue manages asynchronous cleanup of old document versions
type CleanupQueue struct {
	queue      chan CleanupTask
	activeJobs map[string]bool
	mutex      sync.RWMutex
	logger     *logging.Logger
	storage    *AzureStorage
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

var (
	cleanupQueueInstance *CleanupQueue
	cleanupQueueOnce     sync.Once
)

// InitializeCleanupQueue initializes the global cleanup queue singleton
func InitializeCleanupQueue(logger *logging.Logger, storage *AzureStorage) {
	cleanupQueueOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		cleanupQueueInstance = &CleanupQueue{
			queue:      make(chan CleanupTask, constants.CleanupQueueSize),
			activeJobs: make(map[string]bool),
			logger:     logger,
			storage:    storage,
			ctx:        ctx,
			cancel:     cancel,
		}

		// Start the background worker
		cleanupQueueInstance.wg.Add(1)
		go cleanupQueueInstance.worker()

		logger.Info("Cleanup queue initialized", zap.Int("queue_size", constants.CleanupQueueSize))
	})
}

// GetCleanupQueue returns the global cleanup queue instance
func GetCleanupQueue() *CleanupQueue {
	return cleanupQueueInstance
}

// Shutdown gracefully shuts down the cleanup queue
func (cq *CleanupQueue) Shutdown() {
	cq.logger.Info("Shutting down cleanup queue")
	cq.cancel()
	close(cq.queue)

	// Add timeout protection to prevent infinite hanging
	done := make(chan struct{})
	go func() {
		cq.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		cq.logger.Info("Cleanup queue shut down successfully")
	case <-time.After(30 * time.Second):
		cq.logger.Warn("Cleanup queue shutdown timed out, forcing exit")
	}
}

// Schedule adds a cleanup task to the queue with deduplication
func (cq *CleanupQueue) Schedule(task CleanupTask) {
	if cq == nil {
		return
	}

	jobKey := fmt.Sprintf("%s::%s", task.ProviderName, task.Version)

	cq.mutex.RLock()
	if cq.activeJobs[jobKey] {
		cq.mutex.RUnlock()
		cq.logger.Debug("Cleanup already active for provider version, skipping",
			zap.String("provider_name", task.ProviderName),
			zap.String("version", task.Version))
		return
	}
	cq.mutex.RUnlock()

	// Try to schedule without blocking
	select {
	case cq.queue <- task:
		cq.mutex.Lock()
		cq.activeJobs[jobKey] = true
		cq.mutex.Unlock()
		cq.logger.Debug("Cleanup task scheduled",
			zap.String("provider_name", task.ProviderName),
			zap.String("version", task.Version),
			zap.Int32("committed_doc_version", task.CommittedDocVersion))
	default:
		cq.logger.Warn("Cleanup queue full, dropping task",
			zap.String("provider_name", task.ProviderName),
			zap.String("version", task.Version))
	}
}

// worker is the background goroutine that processes cleanup tasks
func (cq *CleanupQueue) worker() {
	defer cq.wg.Done()
	cq.logger.Info("Cleanup worker started")

	for {
		select {
		case <-cq.ctx.Done():
			cq.logger.Info("Cleanup worker stopping gracefully")
			return
		case task, ok := <-cq.queue:
			if !ok {
				cq.logger.Info("Cleanup queue closed, worker stopping")
				return
			}

			// Process task with potential interruption
			cq.processTask(task)
		}
	}
}

// processTask processes a single cleanup task
func (cq *CleanupQueue) processTask(task CleanupTask) {
	jobKey := fmt.Sprintf("%s::%s", task.ProviderName, task.Version)
	var taskCompleted bool
	defer func() {
		cq.mutex.Lock()
		// Only remove from activeJobs if task actually started processing
		if taskCompleted {
			delete(cq.activeJobs, jobKey)
		}
		cq.mutex.Unlock()
	}()

	// Check if context is already canceled before starting
	select {
	case <-cq.ctx.Done():
		cq.logger.Info("Task canceled before processing",
			zap.String("provider_name", task.ProviderName),
			zap.String("version", task.Version))
		return
	default:
	}

	cq.logger.Debug("Processing cleanup task",
		zap.String("provider_name", task.ProviderName),
		zap.String("version", task.Version),
		zap.Int32("committed_doc_version", task.CommittedDocVersion))

	taskCompleted = true

	// Step 1: Grace period for eventual consistency with cancellation check
	timer := time.NewTimer(task.GracePeriod)
	defer timer.Stop()
	select {
	case <-timer.C:
		// Grace period completed normally
	case <-cq.ctx.Done():
		cq.logger.Info("Task canceled during grace period",
			zap.String("provider_name", task.ProviderName),
			zap.String("version", task.Version))
		return
	}

	// Step 2: Use the committed doc version from the task (not current DB state)
	// This ensures each cleanup only deletes versions older than what it was scheduled for
	targetDocVersion := task.CommittedDocVersion

	cq.logger.Info("Starting cleanup for committed doc version",
		zap.String("provider_name", task.ProviderName),
		zap.String("version", task.Version),
		zap.Int32("committed_doc_version", targetDocVersion))

	// Debug: Log URL service configuration for troubleshooting
	cq.logger.Debug("URL service configuration for cleanup",
		zap.String("provider_name", task.ProviderName),
		zap.String("version", task.Version),
		zap.String("url_service_type", fmt.Sprintf("%T", cq.storage.urlService)))

	// Step 3: List all doc versions in storage
	// Create independent timeout context to avoid cascade cancellation
	ctx, cancel := context.WithTimeout(context.Background(), constants.GeneralCleanupTimeout)
	defer cancel()

	// Check cancellation before storage operations
	select {
	case <-cq.ctx.Done():
		cq.logger.Info("Task canceled before storage listing",
			zap.String("provider_name", task.ProviderName),
			zap.String("version", task.Version))
		return
	default:
	}

	basePath := cq.storage.urlService.GenerateDocsBasePath(task.ProviderName, task.Version)
	cq.logger.Debug("Generated base path for cleanup",
		zap.String("provider_name", task.ProviderName),
		zap.String("version", task.Version),
		zap.String("base_path", basePath))

	docVersions, storageErr := cq.storage.ListDocVersions(ctx, basePath)
	if storageErr != nil {

		cq.logger.Error("Failed to list doc versions in storage, skipping cleanup",
			zap.String("provider_name", task.ProviderName),
			zap.String("version", task.Version),
			zap.String("base_path", basePath),
			zap.Error(storageErr))
		return
	}

	cq.logger.Debug("Found doc versions for cleanup",
		zap.String("provider_name", task.ProviderName),
		zap.String("version", task.Version),
		zap.String("base_path", basePath),
		zap.Strings("doc_versions", docVersions))

	// Step 4: Delete old versions with cancellation checks
	for i, docVersion := range docVersions {
		// Check cancellation before each deletion
		select {
		case <-cq.ctx.Done():
			cq.logger.Info("Task canceled during cleanup loop",
				zap.String("provider_name", task.ProviderName),
				zap.String("version", task.Version),
				zap.Int("processed_versions", i))
			return
		default:
		}
		docVerNum, err := cq.storage.urlService.ParseDocVersionNumber(docVersion)
		if err != nil {

			cq.logger.Warn("Failed to parse doc version, skipping",
				zap.String("doc_version", docVersion),
				zap.Error(err))
			continue
		}

		if docVerNum < targetDocVersion {
			// This is an old version, delete it
			versionPath := cq.storage.urlService.GenerateDocsPathWithVersion(task.ProviderName, task.Version, docVerNum)
			cq.logger.Debug("Deleting old doc version directory",
				zap.String("provider_name", task.ProviderName),
				zap.String("version", task.Version),
				zap.String("doc_version", docVersion),
				zap.Int32("doc_ver_num", docVerNum),
				zap.String("version_path", versionPath))

			// Delete old version using optimized directory delete
			err := cq.storage.DeleteDirectoryRecursive(ctx, versionPath)
			if err != nil {
				cq.logger.Error("Failed to delete old doc version directory",
					zap.String("provider_name", task.ProviderName),
					zap.String("version", task.Version),
					zap.String("doc_version", docVersion),
					zap.String("version_path", versionPath),
					zap.Error(err))
			} else {
				cq.logger.Info("Successfully deleted old doc version directory",
					zap.String("provider_name", task.ProviderName),
					zap.String("version", task.Version),
					zap.String("doc_version", docVersion),
					zap.String("version_path", versionPath))
			}
		} else if docVerNum > targetDocVersion {
			// Future version - might be orphaned or active upload
			cq.logger.Warn("Found doc version higher than target, potential orphan",
				zap.String("provider_name", task.ProviderName),
				zap.String("version", task.Version),
				zap.String("doc_version", docVersion),
				zap.Int32("target_doc_version", targetDocVersion))
		}
		// docVerNum == targetDocVersion: keep (current version)
	}

	cq.logger.Info("Cleanup task completed",
		zap.String("provider_name", task.ProviderName),
		zap.String("version", task.Version),
		zap.Int32("target_doc_version", targetDocVersion))
}
