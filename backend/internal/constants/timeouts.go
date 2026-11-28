/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package constants

import "time"

const (
	// Database Transaction Timeouts
	TransactionTimeout = 90 * time.Second // Total transaction timeout

	// Blob Storage Operation Timeouts
	BlobPromotionTimeout  = 60 * time.Second // Maximum time for blob promotion
	BlobValidationTimeout = 10 * time.Second // Post-promotion validation timeout
	BlobCopyTimeout       = 5 * time.Minute  // Azure blob copy operation timeout
	BlobCopyMaxWait       = 30               // Maximum iterations to wait for blob copy (30 seconds)

	// Cleanup and Retry Timeouts
	CleanupRetryBaseDelay = 1 * time.Second  // Base delay for exponential backoff
	CleanupRetryMaxDelay  = 30 * time.Second // Maximum delay between retries
	CleanupGracePeriod    = 10 * time.Second // Wait before cleanup (eventual consistency)
	SyncCleanupTimeout    = 60 * time.Second // Timeout for critical orphan cleanup
	GeneralCleanupTimeout = 30 * time.Second // General cleanup operations timeout

	// Azure Storage Consistency
	AzureConsistencyDelay = 100 * time.Millisecond // Small delay for Azure Blob Storage consistency
	AzureRetryDelay       = 1 * time.Second        // Delay between Azure operation retries

	// Retry Limits
	CleanupMaxRetries    = 3   // Maximum cleanup retry attempts
	BlobUploadMaxRetries = 2   // Maximum blob upload retry attempts
	BlobRetryAttempts    = 500 // Base value for exponential backoff calculation
)
