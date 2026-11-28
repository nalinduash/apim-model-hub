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
│                      Handler Layer                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   Health     │  │   Policy     │  │    Sync      │          │
│  │   Handler    │  │   Handler    │  │   Handler    │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Service Layer                               │
│  ┌──────────────────────────────┐  ┌────────────────────────┐  │
│  │      Policy Service          │  │     Sync Service       │  │
│  │  • Business Logic            │  │  • Policy Publishing   │  │
│  │  • Validation Rules          │  │  • Asset Management    │  │
│  │  │  • Domain Operations         │  │  • Doc Processing     │  │
│  └──────────────┬───────────────┘  └──────────┬─────────────┘  │
│  ┌──────────────┴───────────────┐  ┌──────────┴─────────────┐  │
│  │      URL Service             │  │  Azure Storage Service │  │
│  │  • URL Generation            │  │  • Blob Operations     │  │
│  │  • Path Management           │  │  • Retry Logic         │  │
│  └──────────────────────────────┘  └────────────────────────┘  │
└─────────────────┼──────────────────────────────┼────────────────┘
                  │                              │
                  ▼                              │
┌─────────────────────────────────────────────┐  │
│         Repository Interface                │  │
│  • GetPolicyByName()                        │  │
│  • CreatePolicyVersion()                    │  │
│  • UpsertPolicyDoc()                        │  │
│  • ... (Domain operations)                  │  │
└─────────────────┬───────────────────────────┘  │
                  │                              │
                  ▼                              │
┌─────────────────────────────────────────────┐  │
│         SQLC Repository                     │  │
│  • Raw SQL queries                          │  │
│  • Auto-generated Go code                   │  │
│  • Type-safe database access                │  │
└─────────────────┬───────────────────────────┘  │
                  │                              │
                  ▼                              │
┌─────────────────────────────────────────────┐  │
│         PostgreSQL Database                 │  │
│  ┌───────────────────┐  ┌─────────────────┐ │  │
│  │policy_minor_version│  │policy_patch_version│ │
│  │                   │  │                 │ │  │
│  │ • Metadata        │  │ • Definitions   │ │  │
│  │ • Documentation   │  │ • Patch Versions│ │  │ 
│  │ • Assets          │  │ • Semver Data   │ │  │
│  └───────────────────┘  └─────────────────┘ │  │
│  ┌─────────────────────────────────────────┐ │  │
│  │            policy_docs                  │ │  │
│  │                                         │ │  │
│  │ • Documentation Content                 │ │  │
│  │ • Search Vectors                        │ │  │ 
│  │ • Page Types                            │ │  │
│  └─────────────────────────────────────────┘ │  │
└─────────────────────────────────────────────┘  │
                                                 │
                  ┌──────────────────────────────┘
                  │
                  ▼
┌─────────────────────────────────────────────────┐
│            Azure Blob Storage                   │
│  policies/                                      │
│  ├── policy-name/                               │
│  │   ├── 1.0/                                   │
│  │   │   ├── assets/                            │
│  │   │   │   ├── icon.svg                       │
│  │   │   │   └── banner.png                     │
│  │   │   ├── docs/                              │
│  │   │   │   ├── overview.md                    │
│  │   │   │   ├── configuration.md               │
│  │   │   │   └── examples.md                    │
│  │   │   └── images/                            │
│  │   │       └── diagram.png                    │
│  │   └── 1.1/                                   │
│  │       ├── assets/                            │
│  │       └── docs/                              │
│  └── cleanup-queue/                             │
│      └── old-doc-versions/                      │
└─────────────────────────────────────────────────┘
```

## Data Flow Diagrams

### Read Flow (GET /api/v1/policies/{name})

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
                         │ PolicyHandler │
                         │.GetSummary()  │
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │PolicyService  │
                         │.GetPolicyWith │
                         │LatestVersion()│
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │  Repository   │
                         │.GetLatest     │
                         │PolicyVersion()│
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │   Database    │
                         │ SELECT * FROM │
                         │policy_minor_  │
                         │version WHERE  │
                         │is_latest=true │
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │  Domain Model │
                         │PolicyVersion{}│
                         └───────┬───────┘
                                 │
                                 ▼
                         ┌───────────────┐
                         │ PolicyDTO +   │
                         │{data, meta}   │
                         │  Envelope     │
                         └───────┬───────┘
                                 │
                                 ▼
┌────────┐     JSON       ┌─────────────┐
│ Client │◄───────────────┤  Response   │
└────────┘                └─────────────┘
```

### Sync Flow (POST /api/v1/internal/policies/{name}/versions/{version})

```
┌────────┐   HTTP POST    ┌──────────┐
│CI/CD   ├───────────────►│  Router  │
│Pipeline│/api/v1/internal└─────┬────┘
└────────┘+ multipart/form      │
          metadata (JSON)        │
          docs (ZIP file)        ▼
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
                        │.CreatePolicy  │
                        │Version()      │
                        └───────┬───────┘
                                │
                                ▼
                        ┌───────────────┐
                        │ SyncService   │
                        │.CreatePolicy()│
                        └───────┬───────┘
                                │
        ┌───────────────────────┼───────────────────────┐
        │                       │                       │
        ▼                       ▼                       ▼
┌───────────────┐     ┌────────────────┐      ┌────────────────┐
│Parse metadata │     │Parse docs ZIP  │      │ Generate IDs   │
│ JSON string   │     │Extract MD files│      │ Request ID     │
│   Validate    │     │   Validate     │      │ Trace ID       │
└───────┬───────┘     └────────┬───────┘      └────────┬───────┘
        │                      │                       │
        └──────────────────────┼───────────────────────┘
                               │
                               ▼
┌────────────────────────────────────────────────────────────┐
│              Compute Checksums & Determine Update Type      │
│  • Hash metadata JSON                                      │
│  • Hash documentation content                              │
│  • Compare with existing checksums                         │
│  • Return: NO_CHANGE | METADATA_ONLY | FULL_UPDATE        │
└────────────────────────┬───────────────────────────────────┘
                         │
                         ▼
        ┌────────────────┼────────────────┐
        │                │                │
        ▼                ▼                ▼
┌──────────┐   ┌──────────┐  ┌──────────┐
│ No-Op    │   │ Update   │  │ Upload   │
│ Return   │   │Metadata  │  │Everything│
│ Existing │   │   Only   │  │   New    │
└────┬─────┘   └────┬─────┘  └────┬─────┘
     │              │             │
     │              ▼             ▼
     │       ┌──────────┐  ┌──────────┐
     │       │ Upsert   │  │  Upload  │
     │       │ Policy   │  │ to Azure │
     │       │Minor     │  │ Storage  │
     │       │Version   │  │   Docs   │
     │       └────┬─────┘  └────┬─────┘
     │            │             │
     └──────────┬─┴─────────────┘
                │
                ▼
        ┌───────────────┐
        │   Database    │
        │  Transaction  │
        │ policy_minor_ │
        │   version     │
        └───────┬───────┘
                │
                ▼
┌────────┐    JSON     ┌───────────┐
│CI/CD   │◄────────────┤ {data:    │
│Pipeline│             │{policy    │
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
- Policy, health, sync response DTOs
- Validation rules

### Service Layer (`internal/policy/`, `internal/sync/`, `internal/url/`)

**Policy Service** (`policy/service.go`)
- Business logic for policies
- Pagination logic
- Version immutability checks
- Domain model transformations

**Sync Service** (`sync/service.go`)
- Multipart form processing (`metadata` JSON string + `docs` ZIP)
- Two-stage policy publishing workflow:
  - Stage 1: Patch version release (definition YAML)
  - Stage 2: Minor version publication (metadata + documentation)
- Asset and documentation management
- Azure Storage integration
- Checksum computation and change detection
- Policy definition handling (raw YAML)

**URL Service** (`url/service.go`)
- URL generation for assets and documentation
- Azure Storage path management

**Azure Storage Service** (`sync/azure_storage.go`)
- Blob upload and download operations
- Retry logic and error handling
- Container and path management

### Repository Layer (`internal/policy/`)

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

### Domain Models (`internal/policy/`)

**Models** (`models.go`)
- Core business entities
- Domain logic
- Custom types (StringArray, JSONB handling)

### Infrastructure (`internal/`)

**Config** (`config/`)
- Environment variable loading
- Configuration validation
- Azure Storage configuration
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
- Azure Storage provides shared asset storage

### Database Scaling
- Connection pooling configuration
- Read replicas support (configurable)
- Query optimization via semantic version indexes
- Generated columns for efficient sorting

### Caching Strategy (Current)
- Database-level optimizations with generated columns
- GIN indexes for fast text search
- Materialized search vectors for documentation

### Storage Scaling (Azure)
- Azure Blob Storage for virtually unlimited capacity
- CDN integration ready for global distribution
- Automatic retry mechanisms with exponential backoff
