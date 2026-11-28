# Features

## Backend Features

The Model Hub Backend provides a comprehensive API for discovering the LLM providers and models the API platform supports. Below are the key features:

### Provider Management
- **Provider Discovery**: Browse and search through a catalog of providers with filtering by hosting type and outbound template.
- **Two-Stage Publishing**: Separate provider definition releases from metadata/models publishing.
- **Version Management**: Handle multiple versions with semantic versioning (major.minor.patch) and immutable releases.
- **Batch Provider Resolution**: Retrieve multiple providers in a single request with strategy-based version selection.
- **Strategy-Based Retrieval**: Support for exact, minor, and major version resolution strategies.
- **Semantic Versioning**: Built-in support for semantic versioning with database-level optimization and generated columns.
- **Metadata Management**: Store and retrieve detailed provider metadata including descriptions, hosting, outbound template, connection details, certification, and provider information.
- **Version Immutability**: Once published, provider versions cannot be modified, ensuring consistency.

### Provider Publishing
- **Two-Stage Publishing Process**: 
  - Stage 1: Patch version release (provider definition YAML, gateway template YAML, platform template JSON)
  - Stage 2: Minor version publication (metadata + models + icon)
- **Multipart Form Uploads**: Support for metadata (JSON string), models (JSON file), and an icon (PNG or SVG) in single requests.
- **Database Storage**: Models, icons, and templates are stored in PostgreSQL alongside the metadata; no external storage is needed.
- **Smart Change Detection**: Checksum-based change detection to avoid redundant uploads and processing.
- **Atomic Model Replacement**: A provider version's models are replaced in one transaction when its models file changes.
- **Validation**: Comprehensive validation of provider definitions, templates, metadata, and models.
- **YAML Provider Definitions**: Support for structured provider definitions with parameters and system parameters.
- **Request ID Tracking**: Generate unique request and trace IDs for tracking and debugging.

### Models and Pricing
- **Model Catalog**: List the models of every provider's latest version, or get one model by provider and name.
- **Model Names with Slashes**: Model names such as `1024-x-1024/dall-e-2` are served as the rest of the path.
- **Sorting**: Sort models by name, input cost, output cost, or context window; a model without the field sorts last.
- **Versioned Models**: Models tied to specific provider minor versions; only the latest version's models are served.
- **Pricing File**: Serve every model's pricing in the gateway's own `model_prices.json` format.

### Search and Filtering
- **Full-text Search**: Search providers by display name and description, and models by name.
- **Advanced Filtering**: Filter providers by hosting types and outbound templates with comma-separated values, and models by provider and status.
- **GIN Indexing**: Efficient PostgreSQL GIN indexes for fast text search and JSONB operations.
- **Generated Search Vectors**: Pre-computed tsvector columns for optimized full-text search performance.
- **Optimized Queries**: Separate query paths for different search scenarios (simple listing, search, filters).

### API Design
- **Versioned RESTful API**: Clean REST endpoints with /api/v1 versioning and consistent response formats.
- **Public and Internal APIs**: 
  - Public: `/api/v1/providers/*`, `/api/v1/models/*` and `/api/v1/pricing` for provider and model consumption
  - Internal: `/api/v1/internal/*` for publishing and health checks
- **Standardized Response Format**: 
  - Success: `{data, meta}` structure
  - Paginated: `{count, data, pagination, meta}` structure
  - Error: `{code, message, description, moreInfo, error}` structure
- **Pagination**: Built-in pagination with `offset`, `limit`, and `total` for large result sets.
- **Error Handling**: Structured error responses with HTTP status codes and trace IDs for debugging.
- **CORS Support**: Configurable cross-origin resource sharing for web clients.
- **Request Validation**: Comprehensive path parameter and request body validation middleware.
- **Raw Responses**: Provider definitions and gateway templates served as raw YAML with `text/yaml` content type, platform templates as raw JSON, and icons as images.

### Performance and Scalability
- **Two-Table Architecture**: Optimized database schema separating metadata and provider definitions for better performance.
- **Database Pooling**: Configurable PostgreSQL connection pooling with min/max connection settings.
- **Generated Columns**: PostgreSQL generated columns for semantic version parsing and automatic indexing.
- **Concurrent Processing**: Handle multiple publishing operations concurrently with goroutine coordination.
- **Optimized Indexes**: Specialized indexes for semantic version resolution and full-text search.
- **Generated Sort Keys**: Pricing fields used for sorting are computed into columns when a model is stored.

### Security
- **Input Validation**: Comprehensive validation of all inputs using struct tags, custom validators, and middleware.
- **File Validation**: Secure validation of uploaded files with size limits and type checking.
- **SQL Injection Prevention**: Type-safe database operations using SQLC-generated code.
- **Error Sanitization**: Internal errors don't leak sensitive information to clients.
- **Structured Logging**: Detailed logging with trace IDs for security auditing and debugging.
- **Icon Serving**: Icons are served with `X-Content-Type-Options: nosniff`.

### Extensibility
- **Modular Architecture**: Clean separation of concerns with distinct service layers (provider, model, sync).
- **Configurable Environment**: Comprehensive environment-based configuration for different deployment scenarios.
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
