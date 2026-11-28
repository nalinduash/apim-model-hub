# Architecture Documentation

## System Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                          External Clients                        │
│  (UI App, API Engine, CI/CD Pipeline, Developer Tools)          │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         │ HTTP/HTTPS
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│                      HTTP Layer (Gin Router)                     │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   Recovery   │  │   Logging    │  │Error Handler │          │
│  │  Middleware  │  │  Middleware  │  │  Middleware  │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
│  ┌──────────────┐  ┌──────────────┐                            │
│  │     CORS     │  │  Validation  │                            │
│  │  Middleware  │  │  Middleware  │                            │
│  └──────────────┘  └──────────────┘                            │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Handler Layer                              │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐  ┌────────────┐ │
│  │   Health   │  │  Provider  │  │   Model    │  │    Sync    │ │
│  │  Handler   │  │  Handler   │  │  Handler   │  │  Handler   │ │
│  └────────────┘  └────────────┘  └────────────┘  └────────────┘ │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Service Layer                              │
│  ┌──────────────────┐  ┌──────────────────┐  ┌───────────────┐  │
│  │ Provider Service │  │ Model Service    │  │ Sync Service  │  │
│  │ • Business Logic │  │ • Listing        │  │ • Publishing  │  │
│  │ • Validation     │  │ • Sorting        │  │ • Checksums   │  │
│  │ • Resolution     │  │ • Pricing        │  │ • Models File │  │
│  └──────────────────┘  └──────────────────┘  └───────────────┘  │
└─────────────────┬───────────────────────────────────────────────┘
                  │
                  ▼
┌─────────────────────────────────────────────┐
│         Repository Interfaces               │
│  • GetProviderVersion()                     │
│  • UpsertProviderMinorVersionTx()           │
│  • UpsertProviderModelTx()                  │
│  • ListModels()                             │
│  • ... (Domain operations)                  │
└─────────────────┬───────────────────────────┘
                  │
                  ▼
┌─────────────────────────────────────────────┐
│         SQLC Repository                     │
│  • Raw SQL queries                          │
│  • Auto-generated Go code                   │
│  • Type-safe database access                │
└─────────────────┬───────────────────────────┘
                  │
                  ▼
┌──────────────────────────────────────────────────────┐
│         PostgreSQL Database                          │
│  ┌──────────────────────┐  ┌──────────────────────┐  │
│  │provider_minor_version│  │provider_patch_version│  │
│  │                      │  │                      │  │
│  │ • Metadata           │  │ • Definitions        │  │
│  │ • Connection Details │  │ • Templates          │  │
│  │ • Icons              │  │ • Semver Data        │  │
│  └──────────────────────┘  └──────────────────────┘  │
│  ┌────────────────────────────────────────────────┐  │
│  │           provider_models                      │  │
│  │                                                │  │
│  │ • Model Status                                 │  │
│  │ • Pricing (model_prices.json entries)          │  │
│  │ • Generated Sort Keys                          │  │
│  └────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────┘
```

## Data Flow Diagrams

### Read Flow (GET /api/v1/providers/{name})

```
┌────────┐    HTTP GET     ┌──────────┐
│ Client ├────────────────►│  Router  │
└────────┘   /api/v1/...   └─────┬────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │ Middleware    │
                         │ • Validation  │
                         │ • Logging     │
                         │ • Recovery    │
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │ ProviderHandler │
                         │.GetSummary()  │
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │ProviderService  │
                         │.GetProviderWith │
                         │LatestVersion()│
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │  Repository   │
                         │.GetLatest     │
                         │ProviderVersion()│
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │   Database    │
                         │ SELECT * FROM │
                         │provider_minor_  │
                         │version WHERE  │
                         │is_latest=true │
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │  Domain Model │
                         │ProviderVersion{}│
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │ ProviderDTO +   │
                         │{data, meta}   │
                         │  Envelope     │
                         └───────┬───────┘
                                 │
                                 ▼
┌────────┐     JSON       ┌─────────────┐
│ Client │◄───────────────┤  Response   │
└────────┘                └─────────────┘
```

### Sync Flow (POST /api/v1/internal/providers/{name}/versions/{version})

```
┌────────┐   HTTP POST    ┌──────────┐
│CI/CD   ├───────────────►│  Router  │
│Pipeline│/api/v1/internal└─────┬────┘
└────────┘+ multipart/form      │
          metadata (JSON)        │
          models (JSON file)     │
          icon (optional)        ▼
                        ┌───────────────┐
                        │   Validation  │
                        │  Middleware   │
                        │ (Path Params) │
                        │ValidateMinor  │
                        │Version()      │
                        └───────┬───────┘
                                │
                                ▼
                        ┌───────────────┐
                        │ SyncHandler   │
                        │.CreateProvider│
                        │Version()      │
                        └───────┬───────┘
                                │
                                ▼
                        ┌───────────────┐
                        │ SyncService   │
                        │.CreateProvider│
                        │()             │
                        └───────┬───────┘
                                │
        ┌───────────────────────┼───────────────────────┐
        │                       │                       │
        ▼                       ▼                       ▼
┌───────────────┐     ┌────────────────┐      ┌────────────────┐
│Parse metadata │     │Read models JSON│      │ Generate IDs   │
│ JSON string   │     │and icon (opt.) │      │ Request ID     │
│   Validate    │     │   Validate     │      │ Trace ID       │
└───────┬───────┘     └────────┬───────┘      └────────┬───────┘
        │                      │                       │
        └──────────────────────┼───────────────────────┘
                               │
                               ▼
┌────────────────────────────────────────────────────────────┐
│              Compute Checksums & Determine Update Type      │
│  • Hash metadata JSON                                      │
│  • Hash models file content                                │
│  • Compare with existing checksums                         │
│  • Return: NO_CHANGE | METADATA_ONLY | FULL_UPDATE        │
└────────────────────────┬───────────────────────────────────┘
                         │
                         ▼
        ┌────────────────┼────────────────┐
        │                │                │
        ▼                ▼                ▼
┌──────────┐   ┌──────────┐  ┌──────────┐
│ No-Op    │   │ Update   │  │ Replace  │
│ Return   │   │Metadata  │  │Metadata  │
│ Existing │   │   Only   │  │and Models│
└────┬─────┘   └────┬─────┘  └────┬─────┘
     │              │             │
     │              ▼             ▼
     │       ┌──────────┐  ┌──────────┐
     │       │ Upsert   │  │ Upsert + │
     │       │ Provider │  │ Replace  │
     │       │ Minor    │  │ Provider │
     │       │ Version  │  │  Models  │
     │       └────┬─────┘  └────┬─────┘
     │            │             │
     └──────────┬─┴─────────────┘
                │
                ▼
        ┌───────────────┐
        │   Database    │
        │  Transaction  │
        │provider_minor_│
        │version, models│
        └───────┬───────┘
                │
                ▼
┌────────┐    JSON     ┌───────────┐
│CI/CD   │◄────────────┤ {data:    │
│Pipeline│             │{provider  │
└────────┘             │Name,      │
                       │version,   │
                       │status},   │
                       │meta: {...}}│
                       └───────────┘
```

## Component Responsibilities

### HTTP Layer (`internal/http/`)

**Router** (`router.go`)
- Route definitions
- Middleware attachment
- Handler registration

**Handlers** (`handlers/`)
- HTTP request/response handling
- Request validation (binding)
- DTO conversion
- Error propagation

**Middleware** (`middleware/`)
- `cors.go`: CORS configuration and headers
- `errors.go`: Global error handling, response envelope
- `logging.go`: Request/response logging, trace ID generation
- `recovery.go`: Panic recovery
- `validation.go`: Request parameter and path validation

**DTOs** (`dto/`)
- API request/response structures
- JSON serialization tags
- Standard response envelopes:
  - `BaseResponse{data, meta}` for success
  - `PaginatedResponse{count, data, pagination, meta}` for lists
  - `ErrorResponse{code, message, description, moreInfo, error}` for errors
- Provider, model, health, sync response DTOs
- Validation rules

### Service Layer (`internal/provider/`, `internal/model/`, `internal/sync/`)

**Provider Service** (`provider/service.go`)
- Business logic for providers
- Pagination logic
- Version immutability checks
- Domain model transformations

**Model Service** (`model/service.go`)
- Listing the models of each provider's latest version
- Filtering, sorting, and pagination logic
- Pricing file in the gateway's `model_prices.json` format

**Sync Service** (`sync/service.go`)
- Multipart form processing (`metadata` JSON string + `models` JSON file + optional `icon`)
- Two-stage provider publishing workflow:
  - Stage 1: Patch version release (definition YAML + gateway and platform templates)
  - Stage 2: Minor version publication (metadata + models + icon)
- Models file parsing and validation
- Checksum computation and change detection
- Provider definition and template handling (raw YAML and JSON)

### Repository Layer (`internal/provider/`, `internal/model/`)

**Repository Interface** (`repository.go`)
- Defines data access contract
- Independent of implementation

**SQLC Repository** (`repository_sqlc.go`)
- Implements repository interface
- Uses sqlc-generated code
- Type-safe SQL operations

### Database Layer (`internal/db/`)

**Database Connection** (`db.go`)
- Connection pool management
- Driver initialization
- Schema setup automation

**Schema Management** (`schema.go`, `schema.sql`)
- Two-table architecture implementation
- Automatic schema creation on startup
- Optimized indexes and constraints

**Queries** (`queries/`)
- Raw SQL queries for sqlc
- Parameterized queries
- Type annotations
- Semantic version resolution queries

**SQLC Generated Code** (`sqlc/`)
- Type-safe database operations
- Auto-generated Go structs and methods

### Domain Models (`internal/provider/`, `internal/model/`)

**Models** (`models.go`)
- Core business entities
- Domain logic
- JSONB handling (auth, links, templates, pricing)

### Infrastructure (`internal/`)

**Config** (`config/`)
- Environment variable loading
- Configuration validation
- Allowed hosting types
- DSN construction

**Constants** (`constants/`)
- Application-wide constants
- Default configuration values
- File size limits
- Timeout configurations
- Validation rules

**Logging** (`logging/`)
- Structured logging (Zap)
- Log level management
- Global logger initialization

**Validation** (`validation/`)
- File validation utilities
- Input sanitization

**Errors** (`errs/`)
- Typed error system
- Error codes
- HTTP status mapping
- Error details

## Design Patterns Used

### 1. Repository Pattern
- Abstracts data access
- Allows easy testing with mocks
- Database-agnostic interface

### 2. Service Layer Pattern
- Encapsulates business logic
- Orchestrates operations
- Domain model management

### 3. Middleware Pattern
- Cross-cutting concerns
- Request/response processing
- Error handling

### 4. DTO Pattern
- Separates API models from domain models
- Version API independently
- Hide implementation details

### 5. Dependency Injection
- Explicit dependencies
- Easy testing
- Loose coupling

## Error Handling Strategy

```
Error Occurs in Any Layer
         │
         ▼
    AppError Created
    (Typed Error with
     HTTP status)
         │
         ▼
    Propagated to Handler
    (via c.Error())
         │
         ▼
    Error Middleware
    Catches Error
         │
         ▼
    Convert to ErrorResponse:
    {
      "code": httpStatus,
      "message": "error message",
      "description": "detailed info",
      "moreInfo": "",
      "error": []
    }
         │
         ▼
    JSON Response with
    Appropriate HTTP Status
    (400, 404, 409, 500)
```

## Security Layers

1. **Input Validation**: Gin binding, custom validators
2. **SQL Injection**: Parameterized queries via sqlc
3. **Authentication**: API key middleware
4. **Error Sanitization**: Typed errors, no stack traces to client
5. **HTTPS**: Reverse proxy responsibility
6. **Rate Limiting**: (TODO: Add middleware)

## Scalability Considerations

### Horizontal Scaling
- Stateless application design
- Can run multiple instances behind load balancer
- No in-memory session storage
- Icons, templates, and models are stored in the shared database

### Database Scaling
- Connection pooling configuration
- Read replicas support (configurable)
- Query optimization via semantic version indexes
- Generated columns for efficient sorting

### Caching Strategy (Current)
- Database-level optimizations with generated columns
- GIN indexes for fast text search
- Materialized search vectors for provider names and descriptions

