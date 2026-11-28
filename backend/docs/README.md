# Policy Hub Backend Documentation

Welcome to the Policy Hub Backend documentation. This comprehensive guide covers everything you need to understand, set up, and use the Policy Hub backend service.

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

- **Policy Management**: CRUD operations for API policies
- **Version Control**: Immutable policy versions with documentation
- **Synchronization**: CI/CD integration via sync endpoint
- **Search & Filtering**: Advanced policy discovery
- **Asset Management**: Icons, banners, and media files

## 🔗 Related Documentation

- [Main Project README](../README.md) - Project overview and structure
- [OpenAPI Specification](../api/openapi.yaml) - API contract definition
- [Project Structure](../../PROJECT_STRUCTURE.md) - Codebase organization

1. **Clone the repository**

```bash
git clone <repository-url>
cd wso2-apim-policy-hub/backend
```

2. **Copy environment configuration**

```bash
cp .env.example .env
```

3. **Edit `.env` file with your settings**

```bash
# Set your database credentials and Azure Storage details
vim .env
```

Ensure you configure:
- Database connection (PostgreSQL)
- Azure Storage Account credentials (required)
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
│   │   │   ├── policy_versions.sql
│   │   │   └── policy_docs.sql
│   │   └── sqlc/                       # Generated sqlc code
│   ├── errs/                           # Error handling
│   │   └── errors.go
│   ├── logging/                        # Structured logging
│   │   └── logger.go
│   ├── validation/                     # Input validation
│   │   └── file.go
│   ├── policy/                         # Policy domain
│   │   ├── constants.go                # Policy constants
│   │   ├── models.go                   # Domain models
│   │   ├── repository.go               # Repository interface
│   │   ├── repository_sqlc.go          # SQLC implementation
│   │   ├── service.go                  # Business logic
│   │   └── validations.go              # Policy validation
│   ├── sync/                           # Sync service
│   │   ├── azure_storage.go            # Azure Storage integration
│   │   ├── cleanup_queue.go            # Document cleanup
│   │   ├── markdown.go                 # Markdown processing
│   │   ├── models.go                   # Sync models
│   │   ├── service.go                  # Sync business logic
│   │   └── validations.go              # Sync validation
│   ├── url/                           # URL service
│   │   └── service.go                  # URL generation
│   └── http/                           # HTTP layer
│       ├── router.go                   # Route definitions
│       ├── dto/                        # API DTOs
│       │   └── dto.go
│       ├── handlers/                   # HTTP handlers
│       │   ├── health_handler.go
│       │   ├── policy_handler.go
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
| GET | `/api/v1/policies` | List all policies (paginated) |
| POST | `/api/v1/policies/resolve` | Batch resolve policies with strategies |
| GET | `/api/v1/policies/categories` | Get available categories |
| GET | `/api/v1/policies/providers` | Get available providers |
| GET | `/api/v1/policies/{name}` | Get policy summary with latest version |
| GET | `/api/v1/policies/{name}/versions` | List policy versions (paginated) |
| GET | `/api/v1/policies/{name}/versions/{version}` | Get version metadata |
| GET | `/api/v1/policies/{name}/versions/{version}/definition` | Get policy definition YAML |
| GET | `/api/v1/policies/{name}/versions/{version}/docs` | Get all documentation pages |

### Internal Endpoints (API v1)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/internal/health` | Health check |
| POST | `/api/v1/internal/policies/{name}/versions/{version}` | Publish policy minor version (metadata) |
| POST | `/api/v1/internal/policies/{name}/versions/{version}/release` | Release policy patch version (with definition) |

### Query Parameters

**Pagination** (all list endpoints):
- `offset` (default: 0) - Number of items to skip
- `limit` (default: 20, max: 100) - Number of items to return

**Filtering** (`/api/v1/policies`):
- `search` - Free text search across name and description
- `categories` - Filter by category (comma-separated)
- `providers` - Filter by provider (comma-separated)

## 📝 API Response Format

All JSON endpoints use a standardized response envelope:

**Success Response**:
```json
{
  "data": {
    "policies": [...],
    "categories": [...]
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
  "code": "POLICY_NOT_FOUND",
  "message": "Policy not found",
  "description": "The requested policy does not exist",
  "moreInfo": "https://docs.wso2.com/errors/POLICY_NOT_FOUND",
  "error": {
    "trace_id": "abc123",
    "timestamp": "2026-02-02T12:00:00Z",
    "request_id": "xyz123"
  }
}
```

## 🔄 Policy Publishing Workflow

The Policy Hub supports a two-stage publishing process:

### Stage 1: Release Policy Patch Version (Definition)

```bash
curl -X POST http://localhost:8080/api/v1/internal/policies/rate-limiting/versions/1.1.0/release \
  -H "Content-Type: multipart/form-data" \
  -F "definition=@policy-definition.yaml"
```

This creates a patch version with the actual policy definition.

### Stage 2: Publish Policy Minor Version (Metadata)

```bash
curl -X POST http://localhost:8080/api/v1/internal/policies/rate-limiting/versions/1.1 \
  -H "Content-Type: multipart/form-data" \
  -F "metadata=@metadata.json" \
  -F "documentation=@docs.zip"
```

This creates the policy minor version with:
- Metadata (name, description, categories)
- Documentation (overview, configuration, examples, etc.)

### What happens during publishing:

1. **Release Stage**: Validates and stores the policy definition YAML
2. **Metadata Stage**: Validates metadata and uploads documentation to Azure Storage
3. **Checksums**: Computes checksums to detect changes and avoid redundant updates
4. **Versioning**: Manages semantic versioning and latest version tracking

## 🗄️ Database Schema

### `policy_minor_version` Table

Stores policy metadata with minor version information.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| policy_name | VARCHAR(100) | Unique policy name |
| minor_version | VARCHAR(50) | Minor version (format: major.minor) |
| is_latest | BOOLEAN | Whether this is the latest minor version |
| display_name | VARCHAR(200) | Human-readable name |
| provider | VARCHAR(100) | Provider (e.g., WSO2) |
| description | TEXT | Policy description |
| categories | JSONB | Array of categories |
| logo_path | VARCHAR(500) | Path to logo asset |
| banner_path | VARCHAR(500) | Path to banner asset |
| docs_checksum | VARCHAR(64) | Checksum of documentation |
| metadata_checksum | VARCHAR(64) | Checksum of metadata |
| docs_index | JSONB | Index of documentation pages |
| doc_version | INTEGER | Documentation version |
| display_name_tsvector | tsvector | Generated search vector for display name |
| description_tsvector | tsvector | Generated search vector for description |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Update timestamp |

**Unique constraints**: `(policy_name, minor_version)`

### `policy_patch_version` Table

Stores patch versions with policy definitions.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| policy_name | VARCHAR(100) | Policy name (references minor version) |
| version | VARCHAR(50) | Full version (format: major.minor.patch) |
| definition_yaml | TEXT | Policy definition in YAML |
| release_date | DATE | Release date |
| major_version | INT | Generated major version number |
| minor_version | INT | Generated minor version number |
| patch_version | INT | Generated patch version number |
| minor_version_string | VARCHAR(50) | Generated minor version string |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Update timestamp |

**Unique constraint**: `(policy_name, version)`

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
  "path": "/policies",
  "status": 200,
  "latency": "5ms"
}
```

## 🐛 Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| POLICY_NOT_FOUND | 404 | Policy does not exist |
| POLICY_VERSION_NOT_FOUND | 404 | Version does not exist |
| VALIDATION_FAILED | 400 | Request validation failed |
| INVALID_FILE_FORMAT | 400 | Invalid file format or structure |
| VERSION_ALREADY_EXISTS | 409 | Version already exists and cannot be modified |
| INTERNAL_SERVER_ERROR | 500 | Unexpected server error |
| DATABASE_ERROR | 500 | Database operation failed |
| AZURE_STORAGE_ERROR | 502 | Azure Storage operation failed |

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
DB_USER=policyhub
DB_PASSWORD=policyhub
DB_NAME=policyhub
DB_SSLMODE=disable
DB_MAX_CONNS=25
DB_MIN_CONNS=5

# Azure Storage (Required)
AZURE_STORAGE_ACCOUNT_NAME=your_storage_account
AZURE_STORAGE_ACCOUNT_KEY=your_key==
AZURE_STORAGE_CONTAINER_NAME=policies
POLICY_BASE_PATH=policies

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
docker build -t policyhub:latest .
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

1. Set up Azure Storage Account for policy assets
2. Configure environment variables in `.env` file
3. Run `make docker-up` to start PostgreSQL
4. Run `make run` to start the application
5. Test the API endpoints using the OpenAPI specification
6. Set up monitoring and observability for production deployment
