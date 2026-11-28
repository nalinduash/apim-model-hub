# Setup Guide

## Prerequisites

- Go 1.24.0 or later
- Docker and Docker Compose (recommended) or PostgreSQL 15 or later
- Make (for using Makefile)
- Git

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd wso2-apim-model-hub/backend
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
DB_NAME=modelhub
DB_USER=modelhub
DB_PASSWORD=modelhub
DB_SSLMODE=disable                      # disable/require/verify-ca/verify-full
DB_MAX_CONNS=25                         # max database connections
DB_MIN_CONNS=5                          # min database connections

# CORS Configuration
CORS_ALLOWED_ORIGINS=*                  # comma-separated origins or * for all
CORS_MAX_AGE_HOURS=24                   # preflight cache hours

# Logging
LOG_LEVEL=debug                         # debug/info/warn/error
LOG_FORMAT=json                         # json/console

# Provider Configuration
PROVIDER_RESOLVE_MAX_BATCH_SIZE=100       # max providers per batch request
PROVIDER_HTTP_TIMEOUT=30                  # HTTP client timeout in seconds
PROVIDER_SYNC_TIMEOUT=300                 # sync operation timeout in seconds
PROVIDER_MAX_CONCURRENT_UPLOADS=5         # concurrent upload operations
ADDITIONAL_PROVIDER_HOSTING_TYPES=        # comma-separated hosting types beside hosted, self-hosted
```

### Sample Data

Provider models, icons, and templates are stored in PostgreSQL, so no external storage is needed. To load the
providers and models of the gateway-controllers model-hub catalog into a local database:

```bash
docker-compose exec postgres psql -U modelhub -d modelhub -f /tmp/populate-data.sql
```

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
./bin/modelhub
```

The application will start and automatically:
1. Set up the database schema (using schema.sql)
2. Start the HTTP server on the configured port (default: 8080)

### API Endpoints

Once running, the API will be available at:
- Health check: `http://localhost:8080/api/v1/internal/health`
- Provider APIs: `http://localhost:8080/api/v1/providers`
- Model APIs: `http://localhost:8080/api/v1/models` and `http://localhost:8080/api/v1/pricing`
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
docker build -t modelhub:latest .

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

- **Schema not found**: Database schema is created automatically on startup
- **Go version**: Ensure Go 1.24.0+ is installed: `go version`
- **Clean build**: Run `make clean && make build` if build issues occur
- **Dependencies**: Run `make deps` to refresh dependencies

### Port Conflicts

- **Port 8080 in use**: Change `SERVER_PORT` in `.env` file
- **PostgreSQL port in use**: Change `DB_PORT` in `.env` and docker-compose.yml
- **Check port usage**: `lsof -i :8080` or `netstat -tulpn | grep 8080`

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
| DB_NAME | modelhub | Database name |
| DB_USER | modelhub | Database user |
| DB_PASSWORD | modelhub | Database password |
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

### Provider Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| PROVIDER_RESOLVE_MAX_BATCH_SIZE | 100 | Max providers per batch resolve |
| PROVIDER_HTTP_TIMEOUT | 30 | HTTP client timeout (seconds) |
| PROVIDER_SYNC_TIMEOUT | 300 | Sync operation timeout (seconds) |
| PROVIDER_MAX_CONCURRENT_UPLOADS | 5 | Max concurrent upload operations |
| ADDITIONAL_PROVIDER_HOSTING_TYPES | - | Hosting types allowed beside hosted and self-hosted (comma-separated) |
