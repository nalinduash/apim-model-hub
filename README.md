# API Model Hub

A comprehensive platform for managing and discovering the LLM providers and models the WSO2 API Platform supports. This project provides both a backend API service (built with Go) and a modern frontend application (built with React and TypeScript) for browsing, versioning, and synchronizing providers and their models.

[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8.svg)](https://golang.org/)
[![React](https://img.shields.io/badge/React-19.2+-61dafb.svg)](https://react.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9+-blue.svg)](https://www.typescriptlang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-12+-336791.svg)](https://www.postgresql.org/)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

## ✨ Features

### Backend (Go)
- **Provider Management**: Full CRUD operations for LLM providers
- **Version Control**: Immutable provider versioning with definitions and templates
- **Models and Pricing**: The models of each provider, with their pricing in the gateway's format
- **Synchronization**: CI/CD integration via sync endpoints
- **Search & Filtering**: Advanced provider and model discovery capabilities
- **Asset Management**: Provider icons stored with each version
- **RESTful API**: Well-documented endpoints with OpenAPI specification
- **Database**: PostgreSQL with SQLC-generated type-safe queries
- **Docker Support**: Containerized deployment with docker-compose

### Frontend (React/TypeScript)
- **Provider Discovery**: Intuitive search and filtering interface
- **Models and Pricing**: Browse, sort, and compare the models of every provider
- **Definitions and Templates**: Provider definitions and templates with syntax highlighting
- **Version Management**: Easy browsing of provider versions
- **Theme Support**: Light/dark mode with persistent preferences
- **Fully Responsive**: Optimized for all device sizes
- **Modern UI**: Material-UI components with custom theming

## 🛠️ Tech Stack

### Backend
- **Go** 1.24+ - Backend language
- **Gin** - HTTP web framework
- **PostgreSQL** - Database
- **SQLC** - Type-safe SQL code generation
- **Docker** - Containerization
- **Make** - Build automation

### Frontend
- **React** 19.2+ - UI framework
- **TypeScript** 5.9+ - Type safety
- **Material-UI** 7.3+ - Component library
- **Vite** 7.2+ - Build tool and dev server
- **React Router** - Client-side routing
- **React Markdown** - Markdown rendering

### Monorepo Tools
- **Make** - Unified build automation (root Makefile for cross-project commands)

## 📋 Prerequisites

- **Go**: 1.24.0 or later
- **Node.js**: 18.x or later (tested with v22.14.0)
- **npm**: 9.x or later (tested with v10.9.2)
- **PostgreSQL**: 12 or later
- **Make**: For build automation
- **Git**: For version control
- **Docker**: Optional, provides built-in PostgreSQL database setup. If not using Docker, set up PostgreSQL database separately and configure it in the .env.

## 🚀 Quick Start

### 1. Clone the Repository
```bash
git clone <repository-url>
cd apim-model-hub
```

### 2. Configure Environment
Before starting the setup, configure your environment variables:

**For Backend:**
Copy and edit the environment file:
```bash
cp backend/.env.example backend/.env
```
Edit `backend/.env` with your database connection details and other settings.

**For Frontend:**
Configure the frontend by editing `frontend/public/config.js`:
```javascript
window.config = {
  apiUrl: 'http://localhost:8080/api/v1',
};
```

## 🚀 Setup Options

Choose **one** of the following setup methods. Each provides a complete working environment.

### Option 1: Full Automated Setup
```bash
# With sample data (recommended for first-time users)
make full-setup  # Complete setup with Docker, dependencies, SQLC, sample data, and frontend install
make start       # Start both backend and frontend servers

# Without sample data
make setup       # Complete setup with Docker, dependencies, SQLC, and frontend install (no sample data)
make start       # Start both backend and frontend servers
```
*Use `make full-setup` for a fully functional environment with demo data, or `make setup` for an empty database. Backend at `http://localhost:8080`, Frontend at `http://localhost:3000`.*

### Option 2: Backend + Frontend from Root Directory (Recommended)
```bash
# Choose your database setup:
# For Docker PostgreSQL: make backend-setup
# For existing PostgreSQL: skip to make backend-run

# Start services
make backend-run            # Backend server
make frontend-setup          # Install frontend dependencies
make frontend-dev            # Frontend development server
```
*Recommended for development. Use Docker PostgreSQL for quick setup or existing PostgreSQL if you have your own database.*

### Option 3: Manual Directory Navigation
```bash
cd backend

# Choose your database setup:
# For Docker PostgreSQL: make docker-up
# For existing PostgreSQL: skip to make run

# Start backend
make run

# Start frontend (in another terminal)
cd ../frontend
npm install
npm run dev
```
*Use for manual control with directory changes. Choose Docker or existing PostgreSQL based on your setup.*


## 📁 Project Structure

```
apim-model-hub/
├── backend/                 # Go backend service
│   ├── api/                # OpenAPI specifications
│   ├── cmd/                # Application entry points
│   ├── internal/           # Private application code
│   │   ├── config/        # Configuration management
│   │   ├── db/            # Database layer
│   │   ├── http/          # HTTP handlers and middleware
│   │   ├── logging/       # Logging utilities
│   │   ├── model/         # Model business logic
│   │   ├── provider/      # Provider business logic
│   │   ├── sync/          # Synchronization services
│   │   └── validation/    # Input validation
│   ├── scripts/           # Database scripts
│   ├── docs/              # Backend documentation
│   ├── docker-compose.yml # Docker services
│   ├── Dockerfile         # Container definition
│   ├── Makefile           # Build automation
│   └── go.mod             # Go dependencies
├── frontend/               # React frontend application
│   ├── src/
│   │   ├── components/    # UI components
│   │   ├── contexts/      # React contexts
│   │   ├── hooks/         # Custom hooks
│   │   ├── lib/           # Utilities and constants
│   │   ├── pages/         # Route components
│   │   └── content/       # Static content
│   ├── package.json       # Node dependencies
│   ├── vite.config.ts     # Vite configuration
│   └── tsconfig.json      # TypeScript configuration
├── .gitignore             # Git ignore rules
└── README.md              # This file
```

## 📚 Documentation

### Backend Documentation
Located in `backend/docs/`:
- **[Architecture](./backend/docs/ARCHITECTURE.md)** - System design and data flow
- **[Features](./backend/docs/FEATURES.md)** - Complete feature overview
- **[API Reference](./backend/docs/API_REFERENCE.md)** - All endpoints with examples
- **[Setup Guide](./backend/docs/SETUP.md)** - Detailed installation instructions

### API Specification
- **[OpenAPI Spec](./backend/api/openapi.yaml)** - Complete API contract

## 🛠️ Development

### Backend Development
```bash
make backend-test     # Run tests
make backend-build    # Build binary
make backend-lint     # Lint code
make backend-dev      # Run in development mode
make backend-sqlc     # Generate SQLC code
```

### Frontend Development
```bash
make frontend-build   # Production build
make frontend-preview # Preview production build
make frontend-lint    # Run ESLint
```

### Database Management
```bash
make backend-docker-up      # Start PostgreSQL container
make backend-docker-down    # Stop PostgreSQL container
make backend-docker-clean   # Stop containers and remove volumes (clean DB)
```

```bash
# Connect to your PostgreSQL database and run:
psql -h <your-host> -p <your-port> -U <your-user> -d <your-database> -f backend/scripts/populate-data.sql
```

This will add the providers and models of the gateway-controllers model-hub catalog to your database.

## 🔧 Configuration

### Backend Environment Variables
Create `backend/.env`:
```bash
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_NAME=modelhub
DB_USER=your_username
DB_PASSWORD=your_password
LOG_LEVEL=info
```

### Frontend Configuration
The frontend configuration is managed through `frontend/public/config.js`. This file contains a global `window.config` object that is loaded before the application starts.

To configure the frontend:
1. Open `frontend/public/config.js`
2. Update the `apiUrl` value to match your backend API endpoint:

```javascript
window.config = {
  apiUrl: 'http://localhost:8080/api/v1',  // Change this to your backend URL
};
```

**Note:** Environment variables (`.env` files) are not used for frontend configuration. The configuration is set directly in the `config.js` file.

## Support

For support and questions:
- Check the [documentation](./backend/docs/)
- Open an issue on GitHub
- Review the [API Reference](./backend/docs/API_REFERENCE.md)

---

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.
