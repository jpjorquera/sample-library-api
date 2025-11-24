# Library API

A Go-based REST API for managing a library system with role-based access control (RBAC). Built with **Gin** framework and **PostgreSQL** database.

---

## 🚀 How to run the project

### 📦 Prerequisites

- Go `>=1.24.4`
- PostgreSQL database
- Docker (optional, for containerized deployment)

---

### 🔧 Local environment setup

1. Clone this repository and navigate to the API directory:

```bash
cd api
```

2. Copy the environment template file:

```bash
cp .env.template .env
```

3. Edit `.env` file with your database credentials:

```env
   PORT=8080
   DB_HOST=localhost
   DB_PORT=5432
   DB_NAME=library
   DB_USER=your_db_user
   DB_PASSWORD=your_db_password
   DATABASE_SCHEMA=library
   JWT_SECRET=your-secret-key
```

4. Create the database and run migrations:

```bash
# Create database (if not exists)
createdb library

# Run the database schema script (creates the schema and all tables)
psql -d library -f scripts/db.sql
```

**Note:** The script creates a `library` schema and places all tables within it. Make sure your `DATABASE_SCHEMA` environment variable matches the schema name used in the script.

5. Install dependencies:

```bash
go mod download
```

### Running locally

Start the server:

```bash
go run cmd/server/main.go
```

The server will be available at:

- http://localhost:8080
- http://127.0.0.1:8080

### 🐳 Run with Docker

1. Build the image:

```bash
docker build -t library-api .
```

2. Run the container:

```bash
docker run -p 8080:8080 \
  -e DB_HOST=your_db_host \
  -e DB_PORT=5432 \
  -e DB_NAME=library \
  -e DB_USER=your_db_user \
  -e DB_PASSWORD=your_db_password \
  -e DATABASE_SCHEMA=library \
  -e JWT_SECRET=your-secret-key \
  library-api
```

The API will be exposed at:

- http://localhost:8080
- http://127.0.0.1:8080

---

### 📌 Important dependencies

- **Gin** – HTTP web framework
- **GORM** – ORM for database handling
- **PostgreSQL Driver** – Database driver for PostgreSQL
- **JWT** – JWT token generation and validation (golang-jwt/jwt/v5)
- **godotenv** – Environment variable management
- **CORS** – Cross-origin resource sharing middleware

---

### 📡 Endpoints

#### Public Endpoints

- `POST /api/login` - Authenticate a user and receive a JWT token in an HTTP-only cookie
- `POST /api/logout` - Logout the current user (clears the authentication cookie)
- `GET /health` - Health check endpoint

#### Protected Endpoints

All protected endpoints require authentication via JWT token in an HTTP-only cookie. The token is automatically sent with requests from the browser.

**Books:**

- `GET /api/books` - Get all books in the catalog (requires `view_books` permission)
- `POST /api/books` - Create a new book (requires `create_book` permission)
- `PUT /api/books/:id` - Update a book (requires `update_book` permission)
- `DELETE /api/books/:id` - Delete a book (requires `delete_book` permission)
- `POST /api/books/:id/loan` - Loan a book (requires `loan_book` permission)
- `POST /api/books/:id/reserve` - Reserve a book (requires `reserve_book` permission)

**Users & Loans:**

- `GET /api/users` - Get all users with their roles (requires `view_users` permission)
- `GET /api/users/me/loans` - Get current user's loans (requires `view_own_book_loans` permission)
- `POST /api/users/me/loans/:id/return` - Return a loan (requires `return_own_loan` permission)
- `POST /api/users/me/loans/:id/lend` - Lend a loan to another user (requires `lend_own_book` permission)

#### Example Request

**POST /api/books/:id/loan**

```bash
curl -X POST http://localhost:8080/api/books/1/loan \
  -b cookies.txt
```

Response:

```json
{
  "loan": {
    "id": 1,
    "book_id": 1,
    "user_id": 1,
    "loan_type": "borrow",
    "status": "active",
    "due_date": "2024-12-31T23:59:59Z",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

---

### 📂 Project structure

```
api/
├── cmd/server/main.go          # Application entrypoint
├── internal/
│   ├── config/                 # Application configuration
│   ├── domain/                 # Domain models
│   ├── handler/                # HTTP handlers (Gin)
│   ├── middleware/             # Auth and RBAC middleware
│   ├── repository/             # Data access layer
│   │   ├── mapper/             # Domain to model mappers
│   │   └── model/              # GORM persistence models
│   ├── service/                # Business logic
│   └── server/                 # Server configuration
├── scripts/
│   └── db.sql                  # Database schema and migrations
└── public/                     # Static frontend build output
```

---

### ⚙️ Configuration

The application automatically loads environment variables from the `.env` file in the project root. You can also set them directly in your shell, which will take precedence over the `.env` file.

#### Environment Variables

- `PORT` - Server port (default: `8080`)
- `DB_HOST` - Database host (default: `localhost`)
- `DB_PORT` - Database port (default: `5432`)
- `DB_NAME` - Database name (default: `library`)
- `DB_USER` - Database username
- `DB_PASSWORD` - Database password
- `DATABASE_SCHEMA` - Database schema name (required, default: `library`). The schema is created automatically by the `db.sql` script and is always included in the connection string.
- `JWT_SECRET` - Secret key for signing and validating JWT tokens (default: `your-secret-key`). **Important:** Update on production.
- `CORS_ORIGIN` - Allowed CORS origin (default: `http://localhost:3000`)
- `COOKIE_SECURE` - Set secure flag on cookies (default: `false` for development)

**Note:** This application uses PostgreSQL exclusively.

---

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

---

### ✅ Notes

- The `.env` file is git-ignored. Make sure to copy `.env.template` to `.env` and configure it with your local database credentials.
- Database migrations are handled manually via the `scripts/db.sql` script. Run it once to set up the schema and tables.
- JWT tokens are stored in HTTP-only cookies for security.
- The API uses role-based access control (RBAC) to manage permissions. See the database schema for role and access definitions.
- The `public/` directory contains the built frontend application and is served by the API server in production.
