# Repository Guidelines

## Project Structure & Module Organization
This is a Go API for a cosmetics e-commerce backend using Echo, PostgreSQL, Redis, and a layered DDD-style layout.

- `cmd/api/`: application entry point (`main.go`).
- `config/`: configuration loading and environment bindings.
- `internal/domain/`: entities, repository interfaces, and use cases grouped by domain (`user`, `brand`, `category`, `cosmetic`, `transaction`, `auth`).
- `internal/infrastructure/`: database, Redis, dependency injection container, and concrete repository implementations.
- `internal/interfaces/http/`: Echo router, handlers, and middleware.
- `docs/`: generated Swagger/OpenAPI files.
- `uploads/`: local static upload storage for categories, brands, cosmetics, and testimonials.

## Build, Test, and Development Commands
- `go mod tidy`: install and clean Go module dependencies.
- `go run cmd/api/main.go`: run the API locally; requires PostgreSQL and Redis plus a configured `.env`.
- `go test ./...`: run all Go tests in the module.
- `docker-compose up --build`: build and start the API, PostgreSQL, and Redis containers.
- `docker-compose exec db psql -U postgres -d go_cosmetics`: open a PostgreSQL shell for local database setup.

Use `schema_db.md` as the database schema reference. Swagger is available at `http://localhost:8081/swagger/index.html` when the API is running.

## Coding Style & Naming Conventions
Follow standard Go conventions: format all Go files with `gofmt`, keep package names short and lowercase, and prefer explicit, descriptive identifiers. Keep domain logic in `internal/domain`, transport logic in `internal/interfaces/http`, and external service implementations in `internal/infrastructure`. Name files by responsibility, such as `user_handler.go`, `category_repository.go`, or `usecase.go`.

## Testing Guidelines
Place tests next to the code they cover using Go’s standard `*_test.go` naming convention. Prefer table-driven tests for use cases and repository behavior. Run `go test ./...` before opening a pull request. If a change depends on PostgreSQL or Redis, document the required local service setup in the PR.

## Commit & Pull Request Guidelines
Git history is not available in this workspace, so use clear, imperative commit messages such as `Add category validation` or `Fix transaction total calculation`. Pull requests should include a concise description, testing performed, related issue links when applicable, and screenshots or example requests for API/Swagger-facing changes.

## Security & Configuration Tips
Do not commit real secrets or local `.env` files. Start from `env.example` and keep credentials environment-specific. Treat files in `uploads/` as local development assets unless the deployment plan explicitly persists them.
