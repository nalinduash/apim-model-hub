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
	// File Size Limits (in bytes using bit-shift for clarity)

	// ZIP Archive Limits
	MaxZipTotalSize = 50 << 20 // 50MB total uncompressed ZIP size limit
	MaxZipFileSize  = 10 << 20 // 10MB per individual file in ZIP
	MaxZipFileCount = 1000     // Maximum number of files in ZIP archive
	MaxDocsZipSize  = 20 << 20 // 20MB maximum for documentation ZIP files

	// Multipart Form Limits
	ProviderCreationMultipartLimit = 100 << 20 // 100MB for provider creation (docs zip)
	ProviderReleaseMultipartLimit  = 10 << 20  // 10MB for provider release (definition file)

	// Provider File Limits (consolidating from provider package)
	MaxDefinitionSize = 1 << 20 // 1MB for YAML files

	// Path and Name Limits
	MaxFilePathLength = 255 // Maximum file path length in ZIP entries

	// MIME Detection
	MimeDetectionBufferSize = 512 // Bytes to read for MIME type detection
)
