# SQLC Setup

This project uses [sqlc](https://sqlc.dev/) for type-safe database queries.

## Directory Structure

- `internal/model/db/schema/`: Database schema SQL files
- `internal/model/db/query/`: SQL query files
- `internal/model/db/`: Generated Go code (output directory)

## Installation

Install sqlc:

```bash
# Using go install
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Or using brew (macOS)
brew install sqlc

# Or download from https://github.com/sqlc-dev/sqlc/releases
```

## Usage

### Generate Go code from SQL

```bash
sqlc generate
```

Or use the Makefile:

```bash
make sqlc-generate
```

### Add new tables

1. Create a new SQL file in `internal/model/db/schema/` (e.g., `002_posts.sql`)
2. Define your table schema
3. Run `sqlc generate`

### Add new queries

1. Create or edit SQL files in `internal/model/db/query/`
2. Write your queries with sqlc annotations (e.g., `-- name: GetUserByID :one`)
3. Run `sqlc generate`

## Query Annotations

- `:one` - Returns a single row
- `:many` - Returns multiple rows
- `:exec` - Executes a query without returning rows
- `:execrows` - Executes a query and returns the number of affected rows

## Example Usage in Go

```go
package main

import (
    "context"
    "go-boilerplate/internal/model/db"
    
    "github.com/jackc/pgx/v5/pgxpool"
)

func main() {
    ctx := context.Background()
    
    // Create connection pool
    pool, err := pgxpool.New(ctx, "postgres://user:pass@localhost:5432/dbname")
    if err != nil {
        panic(err)
    }
    defer pool.Close()
    
    // Create queries instance
    queries := db.New(pool)
    
    // Use generated methods
    user, err := queries.GetUserByID(ctx, 1)
    if err != nil {
        panic(err)
    }
    
    println(user.Username)
}
```
