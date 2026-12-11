# Week 7 — Day 4: Repository Pattern + Database Architecture

**Goal:** Refactor your existing Git2Post user endpoints to use Handler → Service → Repository → PostgreSQL.

**Estimated practice time:** 3–4.5 hours.

## Starting point

You already have:

- A working PostgreSQL connection pool.
- A `models.Users` struct.
- User endpoints such as `GET /users`, `GET /users/{id}`, `POST /users`, and `DELETE /users/{id}`.
- Basic error handling.

Do not create a separate practice project. Refactor your existing Git2Post API.

## Part 1 — Create the repository package

Create `internal/repositories/user.go`.

Define a PostgreSQL repository struct that stores the connection pool:

```go
type PostgresUserRepository struct {
    pool *pgxpool.Pool
}
```

Create a constructor:

```go
func NewUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
    return &PostgresUserRepository{pool: pool}
}
```

Tasks:

- [x] Create the `repositories` package.
- [x] Add `PostgresUserRepository`.
- [x] Add `NewUserRepository`.
- [x] Keep the pool private (lowercase `pool`).

## Part 2 — Define the repository interface

Define a small `UserRepository` interface in the service package, where it is consumed:

```go
type UserRepository interface {
    GetAll(ctx context.Context) ([]models.Users, error)
    GetByID(ctx context.Context, id int) (models.Users, error)
    Create(ctx context.Context, user models.Users) (models.Users, error)
    Delete(ctx context.Context, id int) error
}
```

Tasks:

- [x] Understand what each method promises to do.
- [x] Do not put HTTP request or response types in this interface.
- [x] Do not include `*pgxpool.Pool` in the interface methods.

The PostgreSQL repository will satisfy this interface by implementing all four methods.

## Part 3 — Move SQL queries into the repository

Implement all four methods on `PostgresUserRepository`.

### A. GetAll

```go
func (r *PostgresUserRepository) GetAll(ctx context.Context) ([]models.Users, error)
```

Requirements:

- Use `Query()`.
- Iterate using `rows.Next()`.
- Use `rows.Scan()` for each user.
- Close rows with `defer rows.Close()`.
- Check `rows.Err()` after the loop.

### B. GetByID

```go
func (r *PostgresUserRepository) GetByID(ctx context.Context, id int) (models.Users, error)
```

Requirements:

- Use `QueryRow()`.
- Use `Scan()`.
- Translate `pgx.ErrNoRows` into your application-level `ErrUserNotFound`.

### C. Create

```go
func (r *PostgresUserRepository) Create(ctx context.Context, user models.Users) (models.Users, error)
```

Requirements:

- Use `INSERT ... RETURNING`.
- Use `QueryRow()` because you want the created user returned.
- Use parameterized placeholders (`$1`, `$2`, `$3`).
- Handle database errors without exposing raw SQL details to clients.

### D. Delete

```go
func (r *PostgresUserRepository) Delete(ctx context.Context, id int) error
```

Requirements:

- Use `Exec()`.
- Check `RowsAffected()`.
- Return `ErrUserNotFound` if no row was deleted.

Tasks:

- [ ] Implement `GetAll`.
- [ ] Implement `GetByID`.
- [ ] Implement `Create`.
- [ ] Implement `Delete`.
- [ ] Ensure every method accepts `context.Context`.
- [ ] Confirm the repository satisfies `UserRepository`.

Optional compile-time check:

```go
var _ services.UserRepository = (*PostgresUserRepository)(nil)
```

This requires importing the package where the interface is defined. Avoid an import cycle: the repository may depend on the service interface package, but the service package must not import the concrete repository package.

## Part 4 — Refactor the service layer

Update `internal/services/user.go`.

The service should receive the interface, not the connection pool:

```go
type UserService struct {
    repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
    return &UserService{repo: repo}
}
```

Implement service methods:

```go
func (s *UserService) GetUsers(ctx context.Context) ([]models.Users, error) {
    return s.repo.GetAll(ctx)
}

func (s *UserService) GetUser(ctx context.Context, id int) (models.Users, error) {
    if id <= 0 {
        return models.Users{}, ErrInvalidUserID
    }

    return s.repo.GetByID(ctx, id)
}
```

Also implement `CreateUser` and `DeleteUser` by delegating to the repository.

You may add business validation, such as checking that a user's name and email are not empty. Keep database queries out of this package.

Tasks:

- [ ] Add the `UserRepository` interface.
- [ ] Add `UserService`.
- [ ] Add `NewUserService`.
- [ ] Move or adapt user business validation into the service.
- [ ] Remove direct `pgxpool` usage from the service.

## Part 5 — Refactor the handler layer

Update `internal/handlers/user.go`.

The handler should store a service dependency, not a database pool:

```go
type UserHandler struct {
    service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
    return &UserHandler{service: service}
}
```

Update your handlers to call the service:

```go
users, err := h.service.GetUsers(r.Context())
```

For each endpoint:

- [ ] `GET /users` calls `GetUsers`.
- [ ] `GET /users/{id}` calls `GetUser`.
- [ ] `POST /users` decodes JSON, then calls `CreateUser`.
- [ ] `DELETE /users/{id}` calls `DeleteUser`.
- [ ] Keep HTTP status codes and JSON responses in the handler.
- [ ] Map known application errors to HTTP statuses.
- [ ] Log unexpected internal errors without returning raw database errors.

## Part 6 — Wire dependencies in main.go

Your `main.go` creates the dependencies and passes them to the next layer:

```go
pool, err := database.NewPostgresPool(ctx)
if err != nil {
    log.Fatal(err)
}
defer pool.Close()

userRepo := repositories.NewUserRepository(pool)
userService := services.NewUserService(userRepo)
userHandler := handlers.NewUserHandler(userService)
```

Register the routes using `userHandler`.

Tasks:

- [ ] Create the repository using the pool.
- [ ] Create the service using the repository.
- [ ] Create the handler using the service.
- [ ] Register all four user routes.
- [ ] Confirm that only `main.go` wires these concrete dependencies together.

## Part 7 — Add a transaction exercise

Use a transaction for a realistic multi-step operation.

**Scenario:** Create a post and assign two tags to it.

Requirements:

1. Begin a transaction.
2. Insert the post and retrieve its ID using `RETURNING`.
3. Insert both post-tag relationships using the same transaction.
4. Commit only if every operation succeeds.
5. Roll back if an operation fails.

Use `tx.Exec()` or `tx.QueryRow()` for statements inside the transaction. Do not use `pool.Exec()` for those statements.

Possible method:

```go
CreatePostWithTags(ctx context.Context, post models.Post, tagIDs []int) error
```

You can skip implementing this if your post/tag models are not ready. Focus on understanding the transaction flow.

## Part 8 — Test the refactored API

| Test | Expected result |
|---|---|
| Get all users | `200 OK` |
| Get an existing user | `200 OK` |
| Get a nonexistent user | `404 Not Found` |
| Create a valid user | `201 Created` |
| Create a duplicate email | `409 Conflict` |
| Delete an existing user | `204 No Content` |
| Delete a nonexistent user | `404 Not Found` |
| Request with an invalid ID | `400 Bad Request` |

Also verify:

- [ ] No SQL queries remain in handlers.
- [ ] No SQL queries remain in services.
- [ ] Repository methods receive and pass along context.
- [ ] Services depend on an interface.
- [ ] Handlers depend on the service.
- [ ] The application still starts and all routes work.

## Final review

Answer these questions in your own words:

1. What responsibility moved from the service into the repository?
2. Why does `UserService` depend on `UserRepository` instead of `PostgresUserRepository`?
3. Why does the handler no longer need `*pgxpool.Pool`?
4. Where should HTTP status codes be decided?
5. What happens if the second tag insert fails before a transaction is committed?

## Completion criteria

You are done when all four user endpoints work through the new architecture and your handlers and services no longer contain SQL.

**Day 4 outcome:** A more maintainable Go API with clear separation of responsibilities, interface-based service dependencies, and a practical understanding of transactions.
