# Week 7 — Day 3: Connecting PostgreSQL with Go

**Goal:** Connect your Go REST API to PostgreSQL, execute queries safely, scan database results into Go structs, and handle common database errors.

**Estimated time**
- Theory: **1.5–2 hours**
- Practice: **2–3 hours**
- Total: **3.5–5 hours**

## 1. The request-to-database flow

Your API will connect HTTP requests to persistent data:

```text
HTTP request
    ↓
Go handler
    ↓
PostgreSQL connection pool
    ↓
SQL query
    ↓
Go struct
    ↓
JSON response
```

For `GET /users/1`, your handler reads the ID, queries PostgreSQL, scans the result into a Go struct, and returns JSON. PostgreSQL becomes the source of truth instead of an in-memory slice.

## 2. Install pgx

Go's standard library does not include a PostgreSQL driver. A driver provides the communication layer between Go and PostgreSQL.

We will use **pgx**, a PostgreSQL driver and toolkit for Go.

```bash
go get github.com/jackc/pgx/v5
```

For connection pooling, import:

```go
import "github.com/jackc/pgx/v5/pgxpool"
```

`pgx` is PostgreSQL-focused and supports native PostgreSQL features. You may also encounter `database/sql`, a standard-library abstraction that works with different database drivers. In this roadmap, use pgx's native API.

## 3. Connection strings and environment variables

A PostgreSQL connection string contains the connection details:

```text
postgres://postgres:password@localhost:5432/git2post
```

| Part | Meaning |
|---|---|
| `postgres://` | PostgreSQL connection scheme |
| `postgres` | Username |
| `password` | Password |
| `localhost` | Host |
| `5432` | Port |
| `git2post` | Database name |

Do not hardcode credentials in Go source code. Use an environment variable:

```env
DATABASE_URL=postgres://postgres:your_password@localhost:5432/git2post
```

Add `.env` to `.gitignore`. You can commit an `.env.example` containing a placeholder, never real credentials.

Go does not load `.env` files automatically. You can export the variable in your shell or use a package such as `godotenv` for local development.

```bash
export DATABASE_URL="postgres://postgres:your_password@localhost:5432/git2post"
```

Read it in Go:

```go
databaseURL := os.Getenv("DATABASE_URL")
if databaseURL == "" {
    return errors.New("DATABASE_URL is not set")
}
```

## 4. Create a connection pool

A connection pool maintains reusable database connections. Opening a new database connection for every request is inefficient. A pool reuses connections, manages concurrent access, and limits how many connections the application can open.

Create `internal/database/postgres.go`:

```go
package database

import (
    "context"
    "errors"
    "os"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context) (*pgxpool.Pool, error) {
    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        return nil, errors.New("DATABASE_URL is not set")
    }

    config, err := pgxpool.ParseConfig(databaseURL)
    if err != nil {
        return nil, err
    }

    config.MaxConns = 10
    config.MinConns = 2
    config.MaxConnLifetime = time.Hour

    pool, err := pgxpool.NewWithConfig(ctx, config)
    if err != nil {
        return nil, err
    }

    pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    if err := pool.Ping(pingCtx); err != nil {
        pool.Close()
        return nil, err
    }

    return pool, nil
}
```

Key details:
- `pgxpool.ParseConfig()` parses the connection string.
- `pgxpool.NewWithConfig()` creates the pool.
- `pool.Ping()` verifies that PostgreSQL is reachable.
- `pool.Close()` closes the pool.
- `context.WithTimeout()` prevents the ping from waiting indefinitely.

Create the pool once during application startup, not inside each HTTP request.

## 5. The three query methods

### `Exec()` — statements that do not return rows

Use `Exec()` for `INSERT`, `UPDATE`, `DELETE`, and DDL statements.

```go
tag, err := pool.Exec(
    ctx,
    "DELETE FROM users WHERE id = $1",
    userID,
)
if err != nil {
    return err
}

fmt.Println("Rows affected:", tag.RowsAffected())
```

### `Query()` — multiple rows

Use `Query()` when a query may return multiple rows.

```go
rows, err := pool.Query(
    ctx,
    "SELECT id, name, email FROM users ORDER BY id",
)
if err != nil {
    return err
}
defer rows.Close()

for rows.Next() {
    var user User

    if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
        return err
    }

    fmt.Println(user)
}

if err := rows.Err(); err != nil {
    return err
}
```

Remember:
- Close rows with `defer rows.Close()`.
- Use `rows.Next()` to move through the result set.
- Use `rows.Scan()` to copy column values into Go variables.
- Check `rows.Err()` after iteration.

### `QueryRow()` — one row

Use `QueryRow()` when you expect one result, such as finding a user by ID.

```go
var user User

err := pool.QueryRow(
    ctx,
    "SELECT id, name, email FROM users WHERE id = $1",
    userID,
).Scan(&user.ID, &user.Name, &user.Email)

if err != nil {
    return err
}
```

If no row is found, `Scan()` returns `pgx.ErrNoRows`. Handle that separately:

```go
if errors.Is(err, pgx.ErrNoRows) {
    return ErrUserNotFound
}
if err != nil {
    return err
}
```

A missing record is an expected application outcome, not necessarily an internal server failure.

## 6. Scan database results into structs

A database row is not automatically converted into a Go struct. You explicitly scan columns into struct fields.

```go
type User struct {
    ID       int    `json:"id"`
    Name     string `json:"name"`
    Email    string `json:"email"`
    IsActive bool   `json:"is_active"`
}
```

```go
var user User

err := pool.QueryRow(
    ctx,
    `SELECT id, name, email, is_active
     FROM users
     WHERE id = $1`,
    userID,
).Scan(
    &user.ID,
    &user.Name,
    &user.Email,
    &user.IsActive,
)
```

The order of `Scan()` arguments must match the order of columns in `SELECT`.

Notice the `&` operator. `Scan()` needs pointers because it writes values into your variables.

### Nullable database columns

If a database column can be SQL `NULL`, scanning it into a plain Go `int` or `string` may fail. For example, if `posts.user_id` is nullable:

```go
type Post struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    UserID *int   `json:"user_id"`
}
```

A `nil` pointer can represent SQL `NULL`. You can also use pgx nullable types from `pgtype` when you need more explicit control. Choose a representation that preserves the difference between a missing value and a zero value.

## 7. Prevent SQL injection

Never build SQL queries by concatenating user input.

**Unsafe:**

```go
query := "SELECT id, name FROM users WHERE email = '" + email + "'"
rows, err := pool.Query(ctx, query)
```

An attacker could provide input that changes the meaning of the SQL statement.

**Safe:**

```go
rows, err := pool.Query(
    ctx,
    "SELECT id, name FROM users WHERE email = $1",
    email,
)
```

The SQL statement and user-provided value are passed separately. PostgreSQL treats the parameter as data, not SQL syntax.

Rules:
- Use `$1`, `$2`, `$3`, etc. for values.
- Never concatenate client-controlled values into SQL.
- Parameters generally cannot replace table or column names. If dynamic identifiers are necessary, validate them against an explicit allowlist.

## 8. Handle common database errors

Your API should distinguish expected situations from unexpected failures.

| Situation | Example | Typical HTTP response |
|---|---|---|
| Record not found | User ID does not exist | `404 Not Found` |
| Invalid request | Invalid ID or missing required field | `400 Bad Request` |
| Duplicate value | Email already exists | `409 Conflict` |
| Database unavailable | PostgreSQL is unreachable | `500` or `503` |
| Unexpected query failure | Unhandled database error | `500 Internal Server Error` |

Do not expose raw database errors to API clients. They can reveal internal implementation details.

For PostgreSQL-specific errors, pgx exposes `PgError`:

```go
var pgErr *pgconn.PgError

if errors.As(err, &pgErr) {
    switch pgErr.Code {
    case "23505":
        // unique_violation
    case "23503":
        // foreign_key_violation
    }
}
```

Import:

```go
import "github.com/jackc/pgx/v5/pgconn"
```

Useful SQLSTATE codes:

| Code | Meaning |
|---|---|
| `23505` | Unique constraint violation |
| `23503` | Foreign key violation |
| `23502` | Not-null constraint violation |
| `23514` | Check constraint violation |

Keep PostgreSQL-specific error interpretation in an appropriate backend layer. Your handler should not need to understand every database error code.

## 9. Context and timeouts

A `context.Context` carries cancellation and deadlines through your application.

An HTTP request already has a context:

```go
ctx := r.Context()
```

Pass it to database operations:

```go
err := pool.QueryRow(
    ctx,
    "SELECT id, name FROM users WHERE id = $1",
    userID,
).Scan(&user.ID, &user.Name)
```

If the client disconnects or the request is cancelled, the database operation can be cancelled too.

You can add a timeout:

```go
ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
defer cancel()
```

Avoid using `context.Background()` for every query inside a handler. Prefer the request context so cancellation propagates correctly.

## 10. Integrate PostgreSQL into your REST API

For Day 3, keep the architecture simple. Day 4 is where you will introduce the complete Repository Pattern.

A temporary structure:

```text
cmd/
  api/
    main.go
internal/
  database/
    postgres.go
  handlers/
    user_handler.go
  models/
    user.go
```

Create the pool once in `main.go`, then inject it into your handler:

```go
ctx := context.Background()

pool, err := database.NewPostgresPool(ctx)
if err != nil {
    log.Fatal(err)
}
defer pool.Close()

userHandler := handlers.NewUserHandler(pool)
```

The handler can hold a reference to the pool:

```go
type UserHandler struct {
    DB *pgxpool.Pool
}

func NewUserHandler(db *pgxpool.Pool) *UserHandler {
    return &UserHandler{DB: db}
}
```

This is a basic form of dependency injection: the handler receives its database dependency instead of creating its own connection.

## 11. Common mistakes

1. Creating a new pool for every request. Create one pool during startup and reuse it.
2. Forgetting `rows.Close()`. Close query rows to release resources.
3. Not checking `rows.Err()`. Iteration can fail after `Query()` succeeds.
4. Ignoring `pgx.ErrNoRows`. A missing record is not necessarily an internal server error.
5. Concatenating user input into SQL. Use parameterized queries.
6. Scanning nullable columns into non-nullable values. Represent SQL `NULL` correctly.
7. Ignoring request context. Pass `r.Context()` to database operations.
8. Returning raw SQL errors to clients. Log internal details and return safe API messages.
9. Not checking connectivity during startup. Ping the database.
10. Closing the pool after every request. Close it when the application shuts down.

## 12. Knowledge check

Answer these without looking back:

1. What problem does a database driver solve?
2. What is the difference between `Exec()`, `Query()`, and `QueryRow()`?
3. Why should an application use a connection pool?
4. Why does `Scan()` receive pointers?
5. What does `pgx.ErrNoRows` mean?
6. Why are `$1` parameters safer than string concatenation?
7. Why should you check `rows.Err()` after iterating?
8. Why should a handler use `r.Context()` for database operations?
9. What is the difference between a database error and a record-not-found result?
10. Why should the pool be created once during application startup?

## Day 3 completion criteria

- [ ] Connect a Go application to PostgreSQL using pgx.
- [ ] Create and reuse a `pgxpool.Pool`.
- [ ] Execute an INSERT, UPDATE, or DELETE using `Exec()`.
- [ ] Retrieve one row using `QueryRow()`.
- [ ] Retrieve multiple rows using `Query()`.
- [ ] Scan results into Go structs.
- [ ] Handle `pgx.ErrNoRows`.
- [ ] Use parameterized SQL queries.
- [ ] Pass request contexts to database operations.
- [ ] Return safe HTTP errors without exposing database internals.

**Day 4 preview:** Repository Pattern + Database Architecture. You will separate handlers, services, and repositories so your API remains maintainable as it grows.
