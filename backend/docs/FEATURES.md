# Features

## Backend Features

The Policy Hub Backend provides a comprehensive API for managing API management policies. Below are the key features:

### Policy Management
- **Policy Discovery**: Browse and search through a catalog of policies with filtering by categories and providers.
- **Two-Stage Publishing**: Separate policy definition releases from metadata/documentation publishing.
- **Version Management**: Handle multiple versions with semantic versioning (major.minor.patch) and immutable releases.
- **Batch Policy Resolution**: Retrieve multiple policies in a single request with strategy-based version selection.
- **Strategy-Based Retrieval**: Support for exact, minor, and major version resolution strategies.
- **Semantic Versioning**: Built-in support for semantic versioning with database-level optimization and generated columns.
- **Metadata Management**: Store and retrieve detailed policy metadata including descriptions, categories, and provider information.
- **Version Immutability**: Once published, policy versions cannot be modified, ensuring consistency.

### Policy Publishing
- **Two-Stage Publishing Process**: 
  - Stage 1: Patch version release (policy definition YAML)
  - Stage 2: Minor version publication (metadata + documentation)
- **Multipart Form Uploads**: Support for metadata (JSON string) and documentation (ZIP files) in single requests.
- **Azure Storage Integration**: Automatic upload and management of policy documentation in Azure Blob Storage.
- **Smart Change Detection**: Checksum-based change detection to avoid redundant uploads and processing.
- **Documentation Processing**: Extract and process ZIP files containing multiple documentation pages.
- **Validation**: Comprehensive validation of policy definitions, metadata, and documentation structure.
- **YAML Policy Definitions**: Support for structured policy definitions with parameters and system parameters.
- **Request ID Tracking**: Generate unique request and trace IDs for tracking and debugging.

### Documentation
- **Multi-page Documentation**: Support for overview, configuration, examples, FAQ, and troubleshooting documentation.
- **Markdown Processing**: Store and serve documentation in Markdown format.
- **Versioned Documentation**: Documentation tied to specific policy minor versions.
- **Documentation Index**: Structured navigation with file/folder hierarchy and storage path information.
- **ZIP File Support**: Upload documentation as ZIP files with automatic extraction and validation.

### Search and Filtering
- **Full-text Search**: Search policies by name, description, and documentation content.
- **Advanced Filtering**: Filter by categories and providers with comma-separated values.
- **GIN Indexing**: Efficient PostgreSQL GIN indexes for fast text search and JSONB operations.
- **Generated Search Vectors**: Pre-computed tsvector columns for optimized full-text search performance.
- **Optimized Queries**: Separate query paths for different search scenarios (simple listing, search, filters).

### API Design
- **Versioned RESTful API**: Clean REST endpoints with /api/v1 versioning and consistent response formats.
- **Public and Internal APIs**: 
  - Public: `/api/v1/policies/*` for policy consumption
  - Internal: `/api/v1/internal/*` for publishing and health checks
- **Standardized Response Format**: 
  - Success: `{data, meta}` structure
  - Paginated: `{count, data, pagination, meta}` structure
  - Error: `{code, message, description, moreInfo, error}` structure
- **Pagination**: Built-in pagination with `offset`, `limit`, and `total` for large result sets.
- **Error Handling**: Structured error responses with HTTP status codes and trace IDs for debugging.
- **CORS Support**: Configurable cross-origin resource sharing for web clients.
- **Request Validation**: Comprehensive path parameter and request body validation middleware.
- **Raw YAML Responses**: Policy definitions served as raw YAML with `text/yaml` content type.

### Performance and Scalability
- **Two-Table Architecture**: Optimized database schema separating metadata and policy definitions for better performance.
- **Database Pooling**: Configurable PostgreSQL connection pooling with min/max connection settings.
- **Generated Columns**: PostgreSQL generated columns for semantic version parsing and automatic indexing.
- **Concurrent Processing**: Handle multiple publishing operations concurrently with goroutine coordination.
- **Azure Storage Scaling**: Leverage Azure Blob Storage for virtually unlimited asset storage capacity.
- **Optimized Indexes**: Specialized indexes for semantic version resolution and full-text search.
- **Background Processing**: Cleanup queue for managing documentation versions in the background.

### Security
- **Input Validation**: Comprehensive validation of all inputs using struct tags, custom validators, and middleware.
- **File Validation**: Secure validation of uploaded files with size limits and type checking.
- **SQL Injection Prevention**: Type-safe database operations using SQLC-generated code.
- **Error Sanitization**: Internal errors don't leak sensitive information to clients.
- **Structured Logging**: Detailed logging with trace IDs for security auditing and debugging.
- **Azure Storage Security**: Secure integration with Azure Storage using access keys and container isolation.

### Extensibility
- **Modular Architecture**: Clean separation of concerns with distinct service layers (policy, sync, url).
- **Configurable Environment**: Comprehensive environment-based configuration for different deployment scenarios.
- **Storage Abstraction**: Azure Storage integration with abstracted interface for future storage backends.
- **Constants Management**: Centralized application constants for easy configuration and maintenance.
- **Middleware Framework**: Pluggable middleware architecture for cross-cutting concerns.
- **Repository Pattern**: Database abstraction layer using repository pattern with SQLC implementation.

### Developer Experience
- **OpenAPI Specifications**: Comprehensive API documentation with public, internal, and combined specs.
- **Health Monitoring**: Built-in health endpoints (`/api/v1/internal/health`) for system monitoring.
- **Structured Responses**: Consistent JSON response format across all endpoints with metadata and trace IDs.
- **Comprehensive Build Tools**: Automated build, test, and development workflows.
- **Database Schema Management**: SQLC-based type-safe database operations with automatic code generation.
- **Development Environment**: Structured project layout with clear separation of concerns.
