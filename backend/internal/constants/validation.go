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
	// Version Number Limits
	MaxVersionNumber = 999999 // Maximum allowed version number component
	MaxVersionLength = 50     // Maximum length for version strings

	// Search and Query Limits
	MaxWildcardCount = 10  // Maximum number of wildcard characters (%) in search terms
	MaxSearchLength  = 255 // Maximum search term length

	// Pagination Constants (consolidating from provider package)
	DefaultPageSize = 20  // Default pagination page size
	MaxPageSize     = 100 // Maximum pagination page size
	MinPageSize     = 1   // Minimum pagination page size
	MinPageNumber   = 1   // Minimum page number for pagination

	// Content Length Limits (consolidating from provider package)
	MaxProviderNameLength     = 64   // Maximum provider name length
	MaxDisplayNameLength      = 100  // Maximum display name length
	MaxDescriptionLength      = 1500 // Maximum description length
	MaxProviderLength         = 100  // Maximum provider name length
	MaxModelNameLength        = 255  // Maximum model name length
	MaxHostingLength          = 100  // Maximum hosting type length
	MaxOutboundTemplateLength = 100  // Maximum outbound template length
	MaxDefaultURLLength       = 1000 // Maximum default URL length

	// Version Component Limits
	MinVersionComponents   = 1 // Minimum version components (major only)
	MaxVersionComponents   = 3 // Maximum version components (major.minor.patch)
	SemverComponents       = 3 // Standard semver components (major.minor.patch)
	MinorVersionComponents = 2 // Components for major.minor format

	// Network and Config Validation Limits
	MaxPortNumber = 65535 // Maximum valid port number
	MinPortNumber = 1     // Minimum valid port number

	// Retry and Queue Limits
	CleanupQueueSize            = 1000 // Cleanup task queue buffer size
	MaxUniqueViolationRetries   = 3    // Retries on concurrent insert
	MaxProviderResolveBatchSize = 100  // Maximum providers per batch resolve request

	// Channel Buffer Sizes
	ProviderResolveChannelBuffer = 4 // Buffer size for parallel provider resolution

	// Azure Storage Limits
	AzureStorageCheckExistenceMaxResults = 1 // Max results when checking blob existence

	// Regex Match Group Limits
	MinRegexMatchGroups = 2 // Minimum match groups for frontmatter regex

	// Logging and Privacy Limits
	MaxUserAgentDisplayLength = 50 // Maximum user agent length for logging privacy
	IPHashDisplayLength       = 16 // Length of IP hash to display for privacy

	// Navigation Depth Limits
	MaxNavigationDepth = 3 // Maximum depth for documentation navigation folders

	// HTTP Status Codes
	HTTPStatusOK            = 200 // OK status code
	HTTPStatusBadRequest    = 400 // Bad request status code
	HTTPStatusNotFound      = 404 // Not found status code
	HTTPStatusInternalError = 500 // Internal server error status code
)

var (
	// Default Provider Hosting Types
	DefaultProviderHostingTypes = []string{
		"hosted",
		"self-hosted",
	}
)
