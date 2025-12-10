# GoModular

A production-ready modular monolith starter for Go. Build scalable apps with clean architecture, fast development, and easy module separation.

## Features
- Modular architecture (DDD, Clean Architecture)
- Fast HTTP API (Fiber v2)
- PostgreSQL with migrations
- Request validation & standardized responses
- Structured logging, request IDs
- Health checks, Docker-ready
- Hot reload (Air)

## Quick Start
```bash
./setup.sh           # Interactive setup
make run             # Start API (http://localhost:4040)
```

## Project Structure
```
gomodular/
├── internal/modules/   # Feature modules (users, products, etc.)
├── internal/app/       # App init, DI, registry
├── internal/core/      # HTTP, DB, logger, pubsub
├── internal/middleware # Middleware (auth, logging, etc.)
├── migrations/         # DB migrations
├── api/                # Swagger UI
├── Dockerfile, Makefile, .env
└── main.go             # Entry point
```

## Module Pattern
- Handler → Service → Repository → Database
- Each module is independent, testable, and can be split into microservices

## API Endpoints
- `/health` - Health check
- `/api/v1/users` - User CRUD
- `/api/v1/categories` - Category CRUD
- `/api/v1/products` - Product CRUD

## Create a Module
1. Scaffold: `go run main.go gen pkg -n <name>`
2. Add migration: `make migration-create MIGRATION_NAME=create_<name>_table`
3. Implement: dto.go, repository.go, service.go, handler.go
4. Register in `internal/app/init.go`

## Environment
- Edit `.env` for DB and server config

## Testing & Build
```bash
make test        # Run tests
make build       # Build binary
```

## License
Apache 2.0

---
Made with ❤️ for the Go community
