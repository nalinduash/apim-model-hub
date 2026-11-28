# Model Hub Backend Documentation

Welcome to the Model Hub Backend documentation. This comprehensive guide covers everything you need to understand, set up, and use the Model Hub backend service.

## 📚 Documentation Overview

- **[Architecture](./ARCHITECTURE.md)** - System design, components, and data flow
- **[Features](./FEATURES.md)** - Complete feature set and capabilities
- **[API Reference](./API_REFERENCE.md)** - All endpoints with curl examples
- **[Setup Guide](./SETUP.md)** - Installation, configuration, and deployment

## 🚀 Quick Start

For a quick setup, see the [Setup Guide](./SETUP.md) which includes:
- Prerequisites and dependencies
- Configuration options
- Building and running the service
- Database setup with sample data
- Docker deployment
- Makefile targets

## 📖 Key Topics

- **Provider Management**: CRUD operations for LLM providers
- **Version Control**: Immutable provider versions with their models
- **Synchronization**: CI/CD integration via sync endpoint
- **Search & Filtering**: Advanced provider discovery
- **Models and Pricing**: The models of each provider and their pricing

## 🔗 Related Documentation

- [Main Project README](../README.md) - Project overview and structure
- [OpenAPI Specification](../api/openapi.yaml) - API contract definition
- [Project Structure](../../PROJECT_STRUCTURE.md) - Codebase organization

1. **Clone the repository**

```bash
git clone <repository-url>
cd wso2-apim-model-hub/backend
```

2. **Copy environment configuration**

```bash
cp .env.example .env
```

3. **Edit `.env` file with your settings**

```bash
# Set your database credentials
vim .env
```

Ensure you configure:
- Database connection (PostgreSQL)
- Server and logging settings

4. **Install dependencies**

```bash
make deps
```

5. **Start PostgreSQL (using Docker)**

```bash
make docker-up
```

6. **Generate SQLC code (if modified)**

```bash
make sqlc-generate
```

7. **Run the application**

```bash
make run
```

The server will start on `http://localhost:8080`

## 🛠️ Development

### Available Make Commands

```bash
make help                # Show all available commands
make build              # Build the application binary
make run                # Run the application
make test               # Run tests
make clean              # Clean build artifacts
make deps               # Install dependencies
make sqlc-generate      # Generate sqlc code from queries
make docker-up          # Start PostgreSQL container with schema
make docker-down        # Stop PostgreSQL container
make docker-clean       # Stop containers and remove volumes
make lint               # Run linter
make dev                # Run with hot reload (requires air)
```

### Project Structure

```
.
├── api/
│   ├── openapi.yaml                    # Complete OpenAPI 3.0 specification
│   ├── public-openapi.yaml             # Public API specification
│   └── internal-openapi.yaml           # Internal API specification
├── main.go                             # Application entry point
├── internal/
│   ├── config/                         # Configuration management
│   │   └── config.go
│   ├── constants/                      # Application constants
│   │   ├── config_defaults.go
│   │   ├── file_sizes.go
│   │   ├── timeouts.go
│   │   └── validation.go
│   ├── db/                             # Database layer
│   │   ├── db.go                       # Database connection
│   │   ├── schema.go                   # Schema setup
│   │   ├── schema.sql                  # Database schema
│   │   ├── queries/                    # SQL queries for sqlc
│   │   │   ├── provider_versions.sql
│   │   │   ├── provider_models.sql
│   │   │   └── models.sql
│   │   └── sqlc/                       # Generated sqlc code
│   ├── errs/                           # Error handling
│   │   └── errors.go
│   ├── logging/                        # Structured logging
│   │   └── logger.go
│   ├── validation/                     # Input validation
│   │   └── file.go
│   ├── provider/                       # Provider domain
│   │   ├── constants.go                # Provider constants
│   │   ├── models.go                   # Domain models
│   │   ├── repository.go               # Repository interface
│   │   ├── repository_sqlc.go          # SQLC implementation
│   │   ├── service.go                  # Business logic
│   │   └── validations.go              # Provider validation
│   ├── model/                          # Model domain
│   │   ├── constants.go                # Sort keys and orders
│   │   ├── models.go                   # Domain models
│   │   ├── repository.go               # Repository interface
│   │   ├── repository_sqlc.go          # SQLC implementation
│   │   ├── service.go                  # Business logic
│   │   └── validations.go              # Model validation
│   ├── sync/                           # Sync service
│   │   ├── models.go                   # Sync models
│   │   ├── service.go                  # Sync business logic
│   │   └── validations.go              # Sync validation
│   └── http/                           # HTTP layer
│       ├── router.go                   # Route definitions
│       ├── dto/                        # API DTOs
│       │   └── dto.go
│       ├── handlers/                   # HTTP handlers
│       │   ├── health_handler.go
│       │   ├── model_handler.go
│       │   ├── provider_handler.go
│       │   └── sync_handler.go
│       └── middleware/                 # HTTP middleware
│           ├── cors.go
│           ├── errors.go
│           ├── logging.go
│           ├── recovery.go
│           └── validation.go
├── sqlc.yaml                           # SQLC configuration
├── docker-compose.yml                  # PostgreSQL container
├── Makefile                            # Build automation
├── .env.example                        # Environment template
└── README.md                           # This file
```

## 📡 API Endpoints

### Public Endpoints (API v1)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/providers` | List all providers (paginated) |
| POST | `/api/v1/providers/resolve` | Batch resolve providers with strategies |
| GET | `/api/v1/providers/hosting-types` | Get available hosting types |
| GET | `/api/v1/providers/outbound-templates` | Get available outbound templates |
| GET | `/api/v1/providers/{name}` | Get provider summary with latest version |
| GET | `/api/v1/providers/{name}/versions` | List provider versions (paginated) |
| GET | `/api/v1/providers/{name}/versions/{version}` | Get version metadata |
| GET | `/api/v1/providers/{name}/versions/{version}/definition` | Get provider definition YAML |
| GET | `/api/v1/providers/{name}/versions/{version}/templates/gateway` | Get gateway template YAML |
| GET | `/api/v1/providers/{name}/versions/{version}/templates/platform` | Get platform template JSON |
| GET | `/api/v1/providers/{name}/versions/{version}/icon` | Get provider icon |
| GET | `/api/v1/models` | List the models of each provider's latest version (paginated) |
| GET | `/api/v1/models/{provider}/{model}` | Get a model (the name may hold `/`) |
| GET | `/api/v1/pricing` | Get every model's pricing in the gateway's `model_prices.json` format |

### Internal Endpoints (API v1)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/internal/health` | Health check |
| POST | `/api/v1/internal/providers/{name}/versions/{version}` | Publish provider minor version (metadata, models and icon) |
| POST | `/api/v1/internal/providers/{name}/versions/{version}/release` | Release provider patch version (with definition and templates) |

### Query Parameters

**Pagination** (all list endpoints):
- `offset` (default: 0) - Number of items to skip
- `limit` (default: 20, max: 100) - Number of items to return

**Filtering** (`/api/v1/providers`):
- `search` - Free text search across name and description
- `hostingTypes` - Filter by hosting type (comma-separated)
- `outboundTemplates` - Filter by outbound template (comma-separated)

**Filtering and sorting** (`/api/v1/models`):
- `search` - Case-insensitive match on the model name
- `provider` - Filter by provider name
- `status` - Filter by status (`unverified`, `cross-checked`, `verified`)
- `sort` - `name` (default), `inputCost`, `outputCost` or `contextWindow`
- `order` - `asc` (default) or `desc`

## 📝 API Response Format

All JSON endpoints use a standardized response envelope:

**Success Response**:
```json
{
  "data": {
    "providers": [...],
    "hosting": "hosted",
    "outboundTemplate": "openai",
    "modelCount": 224
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-02-02T12:00:00Z",
    "request_id": "xyz123"
  }
}
```

**Paginated Response**:
```json
{
  "count": 57,
  "data": [...],
  "pagination": {
    "offset": 0,
    "limit": 20,
    "total": 57
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2026-02-02T12:00:00Z",
    "request_id": "xyz123"
  }
}
```

**Error Response**:

```json
{
  "code": "PROVIDER_NOT_FOUND",
  "message": "Provider not found",
  "description": "The requested provider does not exist",
  "moreInfo": "https://docs.wso2.com/errors/PROVIDER_NOT_FOUND",
  "error": {
    "trace_id": "abc123",
    "timestamp": "2026-02-02T12:00:00Z",
    "request_id": "xyz123"
  }
}
```

## 🔄 Provider Publishing Workflow

The Model Hub supports a two-stage publishing process:

### Stage 1: Release Provider Patch Version (Definition)

```bash
curl -X POST http://localhost:8080/api/v1/internal/providers/openai/versions/1.0.0/release \
  -H "Content-Type: multipart/form-data" \
  -F "definition=@definition.yaml" \
  -F "gatewayTemplate=@gateway-template.yaml" \
  -F "platformTemplate=@platform-template.json"
```

This creates a patch version with the actual provider definition and the templates generated from it.

### Stage 2: Publish Provider Minor Version (Metadata)

```bash
curl -X POST http://localhost:8080/api/v1/internal/providers/openai/versions/1.0 \
  -H "Content-Type: multipart/form-data" \
  -F "metadata=$(cat metadata.json)" \
  -F "models=@models.json" \
  -F "icon=@icon.png"
```

This creates the provider minor version with:
- Metadata (name, description, hosting, outbound template, connection details, certification)
- Models (an array of models with their status and pricing)
- Icon (optional; when left out the stored icon is kept)

### What happens during publishing:

1. **Release Stage**: Validates and stores the provider definition and templates
2. **Metadata Stage**: Validates metadata and models, and replaces the version's models in one transaction
3. **Checksums**: Computes checksums to detect changes and avoid redundant updates
4. **Versioning**: Manages semantic versioning and latest version tracking

## 🗄️ Database Schema

### `provider_minor_version` Table

Stores provider metadata with minor version information.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| provider_name | VARCHAR(100) | Unique provider name |
| minor_version | VARCHAR(50) | Minor version (format: major.minor) |
| is_latest | BOOLEAN | Whether this is the latest minor version |
| display_name | VARCHAR(200) | Human-readable name |
| provider | VARCHAR(100) | Provider (e.g., WSO2) |
| description | TEXT | Provider description |
| hosting | VARCHAR(100) | Hosting type (e.g., hosted) |
| outbound_template | VARCHAR(100) | Outbound template (e.g., openai) |
| icon | BYTEA | Provider icon |
| default_url | VARCHAR(1000) | Default upstream URL |
| auth | JSONB | Authentication, as published |
| links | JSONB | Links, as published |
| certification_level | VARCHAR(20) | Certification level (e.g., validated) |
| certification_since | VARCHAR(40) | When the level was granted |
| models_checksum | VARCHAR(64) | Checksum of the models file |
| metadata_checksum | VARCHAR(64) | Checksum of metadata and icon |
| display_name_tsvector | tsvector | Generated search vector for display name |
| description_tsvector | tsvector | Generated search vector for description |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Update timestamp |

**Unique constraints**: `(provider_name, minor_version)`

### `provider_patch_version` Table

Stores patch versions with provider definitions.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| provider_name | VARCHAR(100) | Provider name (references minor version) |
| version | VARCHAR(50) | Full version (format: major.minor.patch) |
| definition_yaml | TEXT | Provider definition in YAML |
| gateway_template_yaml | TEXT | Gateway template in YAML |
| platform_template | JSONB | Platform template, as published |
| release_date | DATE | Release date |
| major_version | INT | Generated major version number |
| minor_version | INT | Generated minor version number |
| patch_version | INT | Generated patch version number |
| minor_version_string | VARCHAR(50) | Generated minor version string |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Update timestamp |

**Unique constraint**: `(provider_name, version)`

### `provider_models` Table

Stores the models of each provider minor version.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| provider_minor_version_id | INTEGER | Minor version (foreign key) |
| model_name | VARCHAR(255) | Model name (may hold `/`) |
| status | VARCHAR(20) | unverified, cross-checked or verified |
| source | VARCHAR(255) | Where the pricing came from |
| checked_on | VARCHAR(40) | When the pricing was checked |
| deprecation_date | VARCHAR(40) | When the model is deprecated |
| successor | VARCHAR(255) | Model that replaces it |
| pricing | JSONB | The gateway's model_prices.json entry |
| input_cost_per_token | DOUBLE PRECISION | Generated sort key |
| output_cost_per_token | DOUBLE PRECISION | Generated sort key |
| max_input_tokens | DOUBLE PRECISION | Generated sort key |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Update timestamp |

**Unique constraint**: `(provider_minor_version_id, model_name)`

## 🔐 Security

- **Input Validation**: All inputs validated using Gin binding
- **SQL Injection Protection**: Using parameterized queries via sqlc
- **Error Sanitization**: Internal errors don't leak sensitive info

## 🧪 Testing

Run unit tests:

```bash
make test
```

Run with coverage:

```bash
go test -v -cover ./...
```

The publishing tests also run against PostgreSQL when `TEST_DATABASE_URL` is set; each test uses a schema of its own:

```bash
TEST_DATABASE_URL='postgres://modelhub:modelhub@localhost:5433/modelhub?sslmode=disable' go test ./...
```

## 📊 Logging

Structured JSON logging using Zap:

```json
{
  "level": "info",
  "ts": "2025-11-26T12:00:00.000Z",
  "msg": "HTTP Request",
  "trace_id": "abc123",
  "request_id": "xyz789",
  "method": "GET",
  "path": "/providers",
  "status": 200,
  "latency": "5ms"
}
```

## 🐛 Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| PROVIDER_NOT_FOUND | 404 | Provider does not exist |
| PROVIDER_VERSION_NOT_FOUND | 404 | Version does not exist |
| VALIDATION_FAILED | 400 | Request validation failed |
| INVALID_FILE_FORMAT | 400 | Invalid file format or structure |
| VERSION_ALREADY_EXISTS | 409 | Version already exists and cannot be modified |
| INTERNAL_SERVER_ERROR | 500 | Unexpected server error |
| DATABASE_ERROR | 500 | Database operation failed |
| MODEL_NOT_FOUND | 404 | Model does not exist |

## 🔧 Configuration

Edit `.env` file:

```bash
# Server
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
GIN_MODE=debug
SERVER_READ_TIMEOUT=30
SERVER_WRITE_TIMEOUT=30

# Database
DB_HOST=localhost
DB_PORT=5433
DB_USER=modelhub
DB_PASSWORD=modelhub
DB_NAME=modelhub
DB_SSLMODE=disable
DB_MAX_CONNS=25
DB_MIN_CONNS=5

# Logging
LOG_LEVEL=debug
LOG_FORMAT=json

# CORS
CORS_ALLOWED_ORIGINS=*
CORS_MAX_AGE_HOURS=24
```

## 📦 Deployment

### Docker Build

```bash
docker build -t modelhub:latest .
```

### Production Checklist

- [ ] Use `GIN_MODE=release`
- [ ] Set `LOG_LEVEL=info`
- [ ] Configure PostgreSQL with SSL (`DB_SSLMODE=require`)
- [ ] Set up database backups
- [ ] Configure reverse proxy (nginx/traefik)
- [ ] Enable HTTPS
- [ ] Set up monitoring and alerting

## 🤝 Contributing

1. Follow the existing code structure
2. Write tests for new features
3. Update OpenAPI spec for API changes
4. Run `make lint` before committing
5. Keep commits atomic and well-described

## 📄 License

Copyright © 2025 WSO2

## 🙏 Acknowledgments

- Built with [Gin](https://gin-gonic.com/)
- SQL generation by [sqlc](https://sqlc.dev/)
- Logging by [Zap](https://github.com/uber-go/zap)
- Migrations by [golang-migrate](https://github.com/golang-migrate/migrate)

---

## 🚧 Next Steps

1. Configure environment variables in `.env` file
2. Run `make docker-up` to start PostgreSQL
3. Load sample providers and models with `scripts/populate-data.sql`
4. Run `make run` to start the application
5. Test the API endpoints using the OpenAPI specification
6. Set up monitoring and observability for production deployment
