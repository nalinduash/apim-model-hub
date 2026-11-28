/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package constants

const (
	// Server Configuration Defaults
	DefaultServerPort            = 8080 // Default HTTP server port
	DefaultServerReadTimeout     = 15   // Default read timeout in seconds
	DefaultServerWriteTimeout    = 15   // Default write timeout in seconds
	DefaultServerIdleTimeout     = 60   // Default idle timeout in seconds
	DefaultServerShutdownTimeout = 5    // Default graceful shutdown timeout in seconds

	// Database Configuration Defaults
	DefaultDatabasePort     = 5432 // Default PostgreSQL port
	DefaultDatabaseMaxConns = 100   // Default maximum database connections
	DefaultDatabaseMinConns = 5    // Default minimum database connections

	// CORS Configuration Defaults
	DefaultCORSMaxAgeHours = 12 // Default CORS max age in hours

	// Storage Configuration Defaults
	DefaultStorageRetryAttempts = 3 // Default Azure storage retry attempts
	DefaultStorageRetryDelay    = 2 // Default retry delay in seconds

	// Provider Configuration Defaults
	DefaultProviderHTTPTimeout         = 30  // Default HTTP timeout in seconds
	DefaultProviderSyncTimeout         = 300 // Default sync timeout in seconds (5 minutes)
	DefaultProviderMaxConcurrentUpload = 10  // Default max concurrent uploads

	// Connection and Resource Limits
	MinDatabaseConnections = 1 // Minimum allowed database connections
)
