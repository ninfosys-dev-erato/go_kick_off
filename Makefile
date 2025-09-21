# Makefile for Notes API project
# Provides development commands for building, running, and migrating the database.


# Install Go dependencies
deps:
	go mod tidy

# Install Air for hot reload (if not present)
air-install:
	go install github.com/cosmtrek/air@latest

# Install migrate tool (if not present)
migrate-install:
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run the app with Air for hot reload (development)
dev: deps air-install
	air

# Build the Go binary
build: deps
	go build -o notesapi main.go

# Run database migrations (requires migrate tool)
migrate: migrate-install
	migrate -database "$$DB_URL" -path ./migrations up
