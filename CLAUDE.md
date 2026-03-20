# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

```bash
go run cmd/main.go
```

The server starts on port 8080 (configurable via `SERVER_PORT`).

## Architecture Overview

This is a Go backend using **Gin** (HTTP framework) and **GORM** (ORM for MySQL).

### Project Structure

```
cmd/              # Application entry point
configs/          # Configuration loading from environment variables
internal/
  client/         # External API clients (auth service)
  database/       # Database connection management
  handler/        # HTTP request handlers
  model/          # Data models (GORM entities)
  router/         # Route definitions
```

### Key Components

- **Entry Point**: `cmd/main.go` - loads config, initializes DB, auto-migrates models, sets up router
- **Database**: `internal/database/connection.go` - MySQL connection via GORM with connection pooling
- **Config**: `internal/configs/config.go` - loads from `.env` file via `godotenv`
- **Routes**: `internal/router/setup.go` - defines `/api/v1/*` endpoints and Swagger UI
- **Handlers**: `internal/handler/` - request handlers for login and CRUD operations on items
- **Models**: `internal/model/` - `Item` (database model) and `LoginRequest`
- **Client**: `internal/client/` - `AuthClient` calls external authentication API

### API Endpoints

- `GET /health` - Health check
- `POST /api/v1/login` - User authentication (calls external service)
- `GET/POST/PUT/DELETE /api/v1/items` - CRUD operations
- `GET /swagger/*` - Swagger UI documentation

### External Authentication

The login handler calls `https://apibeta.moledao.io/api/auth/login/intern` with email/password and returns the auth response.

## Configuration

Copy `.env.example` to `.env` and configure:

- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` - MySQL connection
- `SERVER_PORT` - HTTP server port (default: 8080)
- `AUTH_API_URL` - External auth service URL
- `AUTH_API_TIMEOUT` - Auth request timeout in seconds

## Database Migration

Models are auto-migrated on startup via `database.GetDB().AutoMigrate(&model.Item{})`. Add new models here.

## Code Style

- Handlers return `gin.HandlerFunc` for testability
- Use GORM for database operations
- Use Swag comments for API documentation (run `swag init` to regenerate docs)
- Error responses return JSON with descriptive messages

## Workflow & Process Rules
- We use **Spec-Driven Development** with OpenSpec.
- For any non-trivial change/feature/refactor:
    1. ALWAYS start with `/opsx:propose` to create a detailed spec/proposal.
    2. Review and iterate the proposal until approved.
    3. Then use `/opsx:apply` to implement.
    4. After completion, `/opsx:archive`.
- Do NOT jump straight to code changes without approved spec.
- If generating migration/schema, output as separate artifact first.