# Setup Guide

## Prerequisites

- Go 1.24.0 or later
- Docker and Docker Compose (recommended) or PostgreSQL 15 or later
- Azure Storage Account (for file storage)
- Make (for using Makefile)
- Git

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd wso2-apim-policy-hub/backend
```

2. Install dependencies:
```bash
make deps
```

3. Set up PostgreSQL database (using Docker - recommended):
```bash
make docker-up
```

## Configuration

The application uses environment variables for configuration. Copy the example configuration:

```bash
cp .env.example .env
```

Edit the `.env` file with your settings:

```bash
# Server Configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
GIN_MODE=debug                          # debug/release/test
SERVER_READ_TIMEOUT=30                  # seconds
SERVER_WRITE_TIMEOUT=30                 # seconds
SERVER_IDLE_TIMEOUT=60                  # seconds
SERVER_SHUTDOWN_TIMEOUT=10              # seconds

# Database Configuration
DB_HOST=localhost
DB_PORT=5433                            # Note: Docker uses 5433, local PostgreSQL uses 5432
DB_NAME=policyhub
DB_USER=policyhub
DB_PASSWORD=policyhub
DB_SSLMODE=disable                      # disable/require/verify-ca/verify-full
DB_MAX_CONNS=25                         # max database connections
DB_MIN_CONNS=5                          # min database connections

# CORS Configuration
CORS_ALLOWED_ORIGINS=*                  # comma-separated origins or * for all
CORS_MAX_AGE_HOURS=24                   # preflight cache hours

# Logging
LOG_LEVEL=debug                         # debug/info/warn/error
LOG_FORMAT=json                         # json/console

# Azure Storage Configuration (Required)
AZURE_STORAGE_ACCOUNT_NAME=your_storage_account
AZURE_STORAGE_ACCOUNT_KEY=your_storage_key==
AZURE_STORAGE_CONTAINER_NAME=policies
POLICY_BASE_PATH=policies               # base path within container
AZURE_STORAGE_RETRY_ATTEMPTS=3
AZURE_STORAGE_RETRY_DELAY=1             # seconds

# Policy Configuration
POLICY_RESOLVE_MAX_BATCH_SIZE=100       # max policies per batch request
POLICY_HTTP_TIMEOUT=30                  # HTTP client timeout in seconds
POLICY_SYNC_TIMEOUT=300                 # sync operation timeout in seconds
POLICY_MAX_CONCURRENT_UPLOADS=5         # concurrent upload operations
ADDITIONAL_POLICY_CATEGORIES=           # comma-separated additional categories
```

### Azure Storage Setup

The Policy Hub requires an Azure Storage Account for storing policy assets and documentation. Create a storage account in your Azure subscription and add the connection details to your `.env` file.

1. Create Azure Storage Account
2. Create a container named `policies` (or your preferred name)
3. Copy the account name and access key to your `.env` file

## Building

Use the Makefile for building:

```bash
# Build the application
make build

# Clean build artifacts
make clean

# Install dependencies
make deps
```

## Running

### Development Mode

```bash
# Run with hot reload (requires air)
make dev

# Or run directly
make run

# Or use go run
go run main.go
```

### Production Mode

```bash
# Build and run
make build
./bin/policyhub
```

The application will start and automatically:
1. Set up the database schema (using schema.sql)
2. Start the HTTP server on the configured port (default: 8080)

### API Endpoints

Once running, the API will be available at:
- Health check: `http://localhost:8080/api/v1/internal/health`
- Policy APIs: `http://localhost:8080/api/v1/policies`
- OpenAPI docs: See `api/openapi.yaml` for full API specification

## Database Setup

The application automatically creates the database schema when it starts. However, you can also set up the database manually:

### Using Docker (Recommended)

```bash
# Start PostgreSQL with automatic schema setup
make docker-up

# Stop containers
make docker-down

# Stop containers and remove volumes
make docker-clean
```

The `docker-up` command will:
- Start PostgreSQL in a container
- Automatically apply the schema from `internal/db/schema.sql`
- Make the database ready for use


## Docker Setup

### Quick Start with Docker

```bash
# Start the database and set up schema
make docker-up

# Run the application  
make run
```

### Building Docker Image

```bash
# Build the application Docker image
docker build -t policyhub:latest .

# Run with docker-compose
docker-compose up -d
```

## Makefile Targets

| Target | Description |
|--------|-------------|
| `build` | Build the application binary |
| `run` | Run the application |
| `test` | Run all tests |
| `clean` | Remove build artifacts |
| `deps` | Download dependencies |
| `sqlc-generate` | Generate sqlc code from SQL queries |
| `docker-up` | Start PostgreSQL container with schema setup |
| `docker-down` | Stop Docker containers |
| `docker-clean` | Stop containers and remove volumes |
| `lint` | Run linter |
| `dev` | Run in development mode with hot reload |


## Troubleshooting

### Application Issues

- **Azure Storage errors**: Ensure Azure Storage credentials are correct in `.env`
- **Schema not found**: Database schema is created automatically on startup
- **Go version**: Ensure Go 1.24.0+ is installed: `go version`
- **Clean build**: Run `make clean && make build` if build issues occur
- **Dependencies**: Run `make deps` to refresh dependencies

### Port Conflicts

- **Port 8080 in use**: Change `SERVER_PORT` in `.env` file
- **PostgreSQL port in use**: Change `DB_PORT` in `.env` and docker-compose.yml
- **Check port usage**: `lsof -i :8080` or `netstat -tulpn | grep 8080`

### Azure Storage Issues

- **Invalid credentials**: Verify `AZURE_STORAGE_ACCOUNT_NAME` and `AZURE_STORAGE_ACCOUNT_KEY`
- **Container not found**: Ensure the container specified in `AZURE_STORAGE_CONTAINER_NAME` exists
- **Network issues**: Check Azure Storage firewall and access policies

## Environment Variables Reference

### Server Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| SERVER_HOST | 0.0.0.0 | Server bind address |
| SERVER_PORT | 8080 | Server port |
| GIN_MODE | release | Gin mode (debug/release/test) |
| SERVER_READ_TIMEOUT | 30 | HTTP read timeout (seconds) |
| SERVER_WRITE_TIMEOUT | 30 | HTTP write timeout (seconds) |
| SERVER_IDLE_TIMEOUT | 60 | HTTP idle timeout (seconds) |
| SERVER_SHUTDOWN_TIMEOUT | 10 | Graceful shutdown timeout (seconds) |

### Database Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| DB_HOST | localhost | Database host |
| DB_PORT | 5432 | Database port (5433 for Docker) |
| DB_NAME | policyhub | Database name |
| DB_USER | policyhub | Database user |
| DB_PASSWORD | policyhub | Database password |
| DB_SSLMODE | disable | SSL mode (disable/require/verify-ca/verify-full) |
| DB_MAX_CONNS | 25 | Max database connections |
| DB_MIN_CONNS | 5 | Min database connections |

### CORS Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| CORS_ALLOWED_ORIGINS | * | Allowed origins (comma-separated or *) |
| CORS_MAX_AGE_HOURS | 24 | Preflight cache time (hours) |

### Logging Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| LOG_LEVEL | info | Log level (debug/info/warn/error) |
| LOG_FORMAT | json | Log format (json/console) |

### Azure Storage Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| AZURE_STORAGE_ACCOUNT_NAME | - | Storage account name (required) |
| AZURE_STORAGE_ACCOUNT_KEY | - | Storage account access key (required) |
| AZURE_STORAGE_CONTAINER_NAME | - | Container name (required) |
| POLICY_BASE_PATH | policies | Base path within container |
| AZURE_STORAGE_RETRY_ATTEMPTS | 3 | Upload retry attempts |
| AZURE_STORAGE_RETRY_DELAY | 1 | Retry delay (seconds) |

### Policy Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| POLICY_RESOLVE_MAX_BATCH_SIZE | 100 | Max policies per batch resolve |
| POLICY_HTTP_TIMEOUT | 30 | HTTP client timeout (seconds) |
| POLICY_SYNC_TIMEOUT | 300 | Sync operation timeout (seconds) |
| POLICY_MAX_CONCURRENT_UPLOADS | 5 | Max concurrent upload operations |
| ADDITIONAL_POLICY_CATEGORIES | - | Additional categories (comma-separated) |
