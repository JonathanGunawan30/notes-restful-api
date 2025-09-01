# Notes RESTful API

A simple RESTful API for managing notes, built with **Go**, **Fiber**, and **GORM**.
This project is created **for learning purposes only**.

---

## 📌 Features

- CRUD operations for notes:
    - Create a note
    - Retrieve all notes
    - Retrieve a note by ID
    - Update a note
    - Delete a note
- Input validation using `go-playground/validator`
- PostgreSQL integration with GORM ORM
- Consistent JSON response format with envelope (`data`, `message`, `status_code`)
- OpenAPI 3.0 specification (`apispec.yaml` included)

---

## 🛠️ Tech Stack

**Language:**
- Go 1.22+

**Framework & Libraries:**
- [Fiber](https://github.com/gofiber/fiber) - Web framework for HTTP routing
- [GORM](https://gorm.io/) - ORM for Go
- [PostgreSQL Driver for GORM](https://pkg.go.dev/gorm.io/driver/postgres)
- [Go Playground Validator](https://github.com/go-playground/validator) - Struct validation
- [Logrus](https://github.com/sirupsen/logrus) - Logging
- [Viper](https://github.com/spf13/viper) - Configuration management

**Database:**
- PostgreSQL 14+ (or compatible)

---

## 🚀 Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/jonathangunawan30/notes-restful-api.git
```

### 2. Install dependencies

```bash
go mod tidy
```

### 3. Configure environment

Edit `config.yaml`:

```yaml
server:
  port: "3000"

database:
  url: "postgres://postgres:postgres@localhost:5432/notesdb?sslmode=disable"
```

### 4. Run database migration

Make sure PostgreSQL is running and `notesdb` database exists.

Install `golang-migrate` CLI if you haven’t:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Run migration:

```bash
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/notesdb?sslmode=disable" up
```

### 5. Run the application

```bash
go run main.go
```