# Library API

A Go-based REST API for managing a library system.

## Prerequisites

- Go 1.24.4 or higher
- PostgreSQL database

## Setup

1. Copy the environment template file:

   ```bash
   cp .env.template .env
   ```

2. Edit `.env` file with your database credentials:

   ```env
   PORT=8080
   DB_HOST=localhost
   DB_PORT=5432
   DB_NAME=library
   DB_USER=your_db_user
   DB_PASSWORD=your_db_password
   DATABASE_SCHEMA=library
   ```

3. Create the database and run migrations:

   ```bash
   # Create database (if not exists)
   createdb library

   # Run the database schema script (creates the schema and all tables)
   psql -d library -f scripts/db.sql
   ```

   Note: The script creates a `library` schema and places all tables within it. Make sure your `DATABASE_SCHEMA` environment variable matches the schema name used in the script.

4. Install dependencies:

   ```bash
   go mod download
   ```

5. Run the server:
   ```bash
   go run cmd/server/main.go
   ```

## Configuration

The application automatically loads environment variables from the `.env` file in the project root. You can also set them directly in your shell, which will take precedence over the `.env` file.

### Environment Variables

- `PORT` - Server port (default: `8080`)
- `DB_HOST` - Database host (default: `localhost`)
- `DB_PORT` - Database port (default: `5432`)
- `DB_NAME` - Database name (default: `library`)
- `DB_USER` - Database username
- `DB_PASSWORD` - Database password
- `DATABASE_SCHEMA` - Database schema name (required, default: `library`). The schema is created automatically by the `db.sql` script and is always included in the connection string.
- `JWT_SECRET` - Secret key for signing and validating JWT tokens (default: `your-secret-key`). **Important:** Update on production.

**Note:** This application uses PostgreSQL exclusively.

## Development

The `.env` file is git-ignored. Make sure to copy `.env.template` to `.env` and configure it with your local database credentials.

### 🧪 Running tests

All tests can be run using the standard Go tooling. From the project root:

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run tests with coverage
go test ./... -cover
```
