# Week 7 — Day 4: Repository Pattern + Database Architecture

**Goal:** Refactor your Git2Post Go API so handlers, business logic, and database queries have clear responsibilities.

**Estimated theory time:** 3–4 hours.

## 1. Why do we need better architecture?

Your current service functions receive `*pgxpool.Pool` and execute SQL directly. This works, but as the project grows, database code and business logic can become tightly coupled.

We want to separate responsibilities:

```text
HTTP Request
    ↓
Handler
    ↓
Service
    ↓
Repository
    ↓
PostgreSQL
```

| Layer | Responsibility |
|---|---|
| Handler | HTTP input, status codes, JSON responses |
| Service | Business rules and application logic |
| Repository | Database queries and persistence |
| Database | Stores application data |

The repository pattern is not mandatory for every Go project. Use it when it makes your code easier to organize, test, and change.

## 2. The Repository Pattern

A repository is responsible for communicating with the database.

Instead of writing SQL inside a service:

```go
func GetUser(ctx context.Context, pool *pgxpool.Pool, id int) (models.Users, error) {
    // SQL query here
}
```

The service calls a repository method:

```go
func (s *UserService) GetUser(ctx context.Context, id int) (models.Users, error) {
    return s.repo.GetByID(ctx, id)
}
```

The repository owns the SQL query. The service does not need to know how the data is stored.

Example:

```go
type PostgresUserRepository struct {
    pool *pgxpool.Pool
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id int) (models.Users, error) {
    var user models.Users

    err := r.pool.QueryRow(
        ctx,
        `SELECT id, name, email, is_active, created_at
         FROM users
         WHERE id = $1`,
        id,
    ).Scan(
        &user.ID,
        &user.Name,
        &user.Email,
        &user.Is_active,
        &user.Created_at,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return models.Users{}, ErrUserNotFound
    }
    if err != nil {
        return models.Users{}, err
    }

    return user, nil
}
```

The repository receives the pool through its struct. Its methods access it through `r.pool`.

## 3. Interfaces in Go

An interface describes behavior: a set of methods a type must have to satisfy it.

```go
type UserRepository interface {
    GetAll(ctx context.Context) ([]models.Users, error)
    GetByID(ctx context.Context, id int) (models.Users, error)
    Create(ctx context.Context, user models.Users) (models.Users, error)
    Delete(ctx context.Context, id int) error
}
```

This interface says that any type with these four methods satisfies `UserRepository`.

Your PostgreSQL repository can implement these methods. Go satisfies interfaces implicitly; you do not write `implements`.

### Why use an interface?

Your service can depend on the behavior it needs rather than a concrete PostgreSQL implementation:

```go
type UserService struct {
    repo UserRepository
}
```

This makes it easier to test the service with a fake repository and replace the database implementation if needed.

**Go convention:** Keep interfaces small and define them near the code that consumes them when that makes the dependency clear. Do not create interfaces for every struct automatically.

## 4. The Service Layer

The service contains business rules. It should not:
- Read `http.Request`.
- Write HTTP responses.
- Know SQL syntax.
- Depend directly on `pgxpool` when using the repository abstraction.

Example:

```go
type UserService struct {
    repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
    return &UserService{repo: repo}
}

func (s *UserService) GetUser(ctx context.Context, id int) (models.Users, error) {
    if id <= 0 {
        return models.Users{}, ErrInvalidUserID
    }

    return s.repo.GetByID(ctx, id)
}
```

The service validates the ID as an application rule, then delegates persistence to the repository.

## 5. Dependency Injection

Dependency Injection (DI) means providing a component with the dependencies it needs instead of making it create those dependencies itself.

Example:

```go
userRepo := repositories.NewUserRepository(pool)
userService := services.NewUserService(userRepo)
userHandler := handlers.NewUserHandler(userService)
```

Your application entry point (`main.go`) wires the components together.

A repository constructor might look like:

```go
func NewUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
    return &PostgresUserRepository{pool: pool}
}
```

The important idea is that `main.go` creates dependencies and passes them to the next layer.

## 6. Context Propagation

Pass the request context through every layer:

```text
Handler: r.Context()
    ↓
Service: GetUser(ctx, id)
    ↓
Repository: GetByID(ctx, id)
    ↓
pgx: QueryRow(ctx, ...)
```

Why?
- If the client disconnects, the request context is cancelled.
- Database operations can stop when their context is cancelled.
- A timeout can limit how long an operation runs.

Example:

```go
ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
defer cancel()
```

Do not replace the incoming request context with `context.Background()` inside the service or repository. That would break cancellation propagation.

## 7. Transactions

A transaction groups multiple database operations into one logical unit. Either all operations succeed, or none of them are committed.

Example:

```go
tx, err := pool.Begin(ctx)
if err != nil {
    return err
}
defer tx.Rollback(ctx)

// Execute related SQL operations using tx.

if err := tx.Commit(ctx); err != nil {
    return err
}
```

Use `tx` for queries inside the transaction, not `pool`.

Example use case: creating a post and assigning its tags. If assigning a tag fails, you may want the post creation rolled back too.

`defer tx.Rollback(ctx)` is a safety net. After a successful commit, the rollback has no effect.

## 8. Suggested project structure

```text
git2post/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── database/
│   │   └── postgres.go
│   ├── handlers/
│   │   └── user.go
│   ├── services/
│   │   └── user.go
│   ├── repositories/
│   │   └── user.go
│   └── models/
│       └── user.go
├── .env
├── .env.example
├── .gitignore
└── go.mod
```

This is a practical starting point, not a universal Go standard.

## 9. Knowledge check

1. Why should a service avoid writing SQL directly when using the Repository Pattern?
2. What does a Go interface describe?
3. Which layer should translate an HTTP request into application input?
4. Why should `r.Context()` be passed through the service to the repository?
5. When would you use a database transaction?

**Day 4 outcome:** Your API will have a clear separation between handlers, services, and repositories, preparing you to refactor your user endpoints using this architecture.
