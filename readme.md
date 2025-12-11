# GoLangOps

A scalable Go backend API with JWT-based authentication, Postgres, and Docker. Built with Go, chi router, GORM ORM, and JWT authentication. Supports auto migrations for rapid development.

---

## Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Setup & Installation](#setup--installation)
- [Development Setup](#development-setup-with-hot-reload)
- [Run the Project](#run-the-project)
- [API Endpoints](#api-endpoints)
- [Future Enhancements](#future-enhancements)
- [License](#license)

---

## Features

- REST API built with Go and chi router
- JWT-based authentication (signup/login)
- Passwords securely hashed with bcrypt
- Auto database migrations with GORM
- Dockerized for easy local development
- Structured project layout (`cmd/`, `internal/`, `pkg/`)

---

## Tech Stack

- **Backend:** Go 1.24
- **Router:** chi
- **Database:** PostgreSQL
- **ORM:** GORM
- **Authentication:** JWT ([github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt))
- **Password Hashing:** bcrypt
- **Environment Variables:** godotenv
- **Hot Reload (Dev):** Air
- **Containerization:** Docker & Docker Compose

---

## Project Structure

```
GoLangOps/
├── cmd/                    # Main entry point of API
│   └── api/
│       └── main.go
├── internal/               # Private/internal packages
│   ├── config/             # Configuration helpers
│   │   └── config.go
│   ├── db/                 # Database initialization
│   │   └── postgres.go
│   ├── handlers/           # API handlers (signup/login/health)
│   │   └── auth.go
│   └── middleware/         # JWT middleware
│       └── jwt.go
├── pkg/                    # Public reusable packages (optional)
├── Dockerfile              # Production Docker build
├── Dockerfile.dev          # Development Docker build (with Air)
├── docker-compose.yml      # Production services (API + DB)
├── docker-compose.dev.yml  # Development services (API + DB with hot reload)
├── .air.toml               # Air configuration for hot reloading
├── .env.example            # Environment variables template
├── .env                    # Environment variables (not in git)
└── go.mod / go.sum         # Go module dependencies
```

---

## Setup & Installation

### 1. Clone the repository

```sh
git clone https://github.com/yourusername/GoLangOps.git
cd GoLangOps
```

### 2. Install Go dependencies

```sh
go mod tidy
```

### 3. Create `.env` file in project root

```sh
cp .env.example .env
```

Then edit `.env` and set your configuration:

```
DATABASE_URL=postgres://postgres:postgres@db:5432/appdb?sslmode=disable
JWT_SECRET=your_super_secret_key_change_this_in_production
SERVER_PORT=8080
```

---

## Development Setup with Hot Reload

For seamless development with automatic code reloading, use the development Docker setup:

### How It Works

The development environment uses:

- **Air** - A live reload utility for Go that watches file changes and automatically rebuilds your application
- **Bind Mount** - Your local project directory is mounted into the container, so changes are instantly synced
- **Health Checks** - PostgreSQL waits to be fully ready before the API starts

### Getting Started

1. **Start the development environment:**

```sh
docker compose -f docker-compose.dev.yml up --build
```

2. **Make changes to your code:**

Edit any `.go` files in your project. Air automatically detects changes and rebuilds the binary.

3. **Test your changes:**

The API reloads instantly on [http://localhost:8080](http://localhost:8080) without container restart.

### What Happens Behind the Scenes

1. **File Detection:** Air watches all `.go` files in your project
2. **Rebuild:** When a change is detected, Air runs `go build` automatically
3. **Restart:** The binary restarts with updated code
4. **Code Sync:** Bind mount ensures your local code is always in sync with the container
5. **Database:** PostgreSQL persists data across reloads thanks to the volume

### Configuration

Air settings are configured in [`.air.toml`](.air.toml):

- **Rebuild delay:** 1000ms (prevents multiple rebuilds on rapid changes)
- **Excluded files:** `*_test.go`, vendor files
- **Build command:** `go build -o ./tmp/main ./cmd/api`

---

## Run the Project

### Production Setup with Docker Compose

```sh
docker compose up --build
```

- API runs on [http://localhost:8080](http://localhost:8080)
- Postgres runs on port 5432
- Multi-stage build minimizes vulnerabilities

### Local Development Without Docker

- Start Postgres manually and set `DATABASE_URL` in `.env`
- Run the API:

```sh
go run ./cmd/api
```

- Auto migration will create the `users` table

---

## API Endpoints

### Postman Collection

[![Run in Postman](https://run.pstmn.io/button.svg)](https://app.getpostman.com/run-collection/43935529-2da86d90-937a-412e-85f9-c7447a9598c7?action=share&creator=43935529)

Or [view the collection](https://anupamamorapitiya.postman.co/workspace/Anupama-Morapitiya's-Workspace~15e8882f-df0e-498f-8ca2-26e6c9da1525/collection/43935529-2da86d90-937a-412e-85f9-c7447a9598c7?action=share&creator=43935529) directly.

### Available Endpoints

| ------ | -------- | ------------------------ | :-----------: |
| GET | /health | Health check | ❌ No |
| POST | /signup | Create a new user | ❌ No |
| POST | /login | Authenticate and get JWT | ❌ No |
| GET | /profile | Protected route example | ✅ Yes |

### Signup Request Example

```json
{
	"name": "John Doe",
	"email": "john@example.com",
	"password": "password123"
}
```

### Login Request Example

```json
{
	"email": "john@example.com",
	"password": "password123"
}
```

### Authorization Header for protected routes

```
Authorization: Bearer <JWT_TOKEN>
```

---

## Future Enhancements

- Add refresh tokens
- Role-based access control
- Versioned DB migrations with golang-migrate
- More CRUD endpoints for users
- Logging & structured error responses

---

## License

MIT License – see LICENSE file.
