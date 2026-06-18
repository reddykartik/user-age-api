# User Age API

Simple CRUD REST API built with Go, PostgreSQL, SQLC, Goose migrations, Docker, and Nix.

This project was created to demonstrate backend fundamentals including:

* REST API design
* PostgreSQL integration
* Database migrations
* Dockerized development
* Reproducible development environment with Nix
* Graceful shutdown
* Testing and benchmarking

---

# Features

* Create user
* Get user by ID
* List users with pagination
* Update user
* Delete user
* Automatic age calculation from DOB
* PostgreSQL persistence
* Goose database migrations
* Docker Compose setup
* Graceful shutdown
* SQLC generated queries

---

# Tech Stack

* Go
* Fiber
* PostgreSQL
* SQLC
* Goose
* Docker
* Docker Compose
* Nix (optional)

---

# Project Structure

```text
.
├── Dockerfile
├── LICENSE
├── cmd
│   └── server
│       └── main.go
├── config
│   ├── config.go
│   └── database.go
├── db
│   ├── migrations
│   │   ├── 001_init.sql
│   │   └── 002_seed.sql
│   ├── query
│   │   └── users.sql
│   └── sqlc
│       ├── db.go
│       ├── models.go
│       └── users.sql.go
├── docker-compose.yaml
├── flake.lock
├── flake.nix
├── go.mod
├── go.sum
├── internal
│   ├── handler
│   │   ├── response.go
│   │   └── user.go
│   ├── logger
│   │   └── logger.go
│   ├── middleware
│   │   └── middleware.go
│   ├── models
│   │   └── user.go
│   ├── repository
│   │   └── user.go
│   ├── routes
│   │   └── routes.go
│   └── services
│       ├── age.go
│       ├── age_test.go
│       ├── date.go
│       ├── user.go
│       └── validator.go
├── readme.md
├── scripts
│   └── reset-db.sh
├── sqlc.yaml
└── tests
    └── user_api_test.go

```

---

# Running with Docker (Recommended)

## Start

```bash
docker compose up --build
```

API:

```text
http://localhost:3000
```

---

## Stop

```bash
docker compose down
```

---

## Remove containers + database

```bash
docker compose down -v
```

---

# Database Migrations

Migrations run automatically on container startup using Goose.

Files:

```text
db/migrations/
```

Create migration:

```bash
goose create add_users_table sql
```

Run manually:

```bash
goose up
```

Rollback:

```bash
goose down
```

---

# Running Locally (without Docker)

## Enter nix environment

```bash
nix develop
```

Start PostgreSQL.

Run migrations.

Start API:

```bash
go run cmd/server/main.go
```

---

# Environment Variables

```env
APP_PORT=3000

DATABASE_URL=postgres://postgres:postgres@postgres:5432/users_api
```

---

# API Endpoints

## Create User

```http
POST /users
```

Request:

```json
{
  "name":"Kartik",
  "dob":"2003-02-15"
}
```

---

## Get User

```http
GET /users/1
```

---

## List Users

```http
GET /users?page=1&limit=10
```

---

## Update User

```http
PUT /users/1
```

Request:

```json
{
  "name":"Kartik",
  "dob":"2003-02-15"
}
```

---

## Delete User

```http
DELETE /users/1
```

---

# Example Requests

Create:

```bash
curl \
-X POST \
http://localhost:3000/users \
-H "Content-Type: application/json" \
-d '{
"name":"Kartik",
"dob":"2003-02-15"
}'
```

Get:

```bash
curl http://localhost:3000/users/1
```

Delete:

```bash
curl -X DELETE http://localhost:3000/users/1
```

Update:

```bash
curl \
-X PUT \
http://localhost:3000/users/1 \
-H "Content-Type: application/json" \
-d '{
"name":"Kartik",
"dob":"2003-02-15"
}'
```

---

# Testing

Run tests:

```bash
go test ./...
```

Coverage:

```bash
go test ./... -cover
```

---

# Benchmarking

Example:

```bash
ab -n 10000 -c 100 http://localhost:3000/users
```

---

# Graceful Shutdown

Supports graceful shutdown.

Press:

```text
CTRL + C
```

Server waits for active requests to finish before stopping.

---

# SQLC

Generate queries:

```bash
sqlc generate
```

---

# Notes

This project includes both:

* Docker → runtime reproducibility
* Nix → development reproducibility

You can use either independently.

---

