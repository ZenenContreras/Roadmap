# Week 7 — Day 3: PostgreSQL + Go Practice

**Goal:** Connect your existing Go REST API to the PostgreSQL database you created on Days 1 and 2.

**Estimated time:** **2–3 hours**

Work inside your existing Go API project. Do not create a separate practice project.

---

## Before you start

### 1. Check your database

Make sure PostgreSQL is running and your database contains the tables from Day 2:

- `users`
- `posts`
- `repositories`
- `user_profiles`
- `tags`
- `post_tags`

You should also have the sample data you inserted on Day 2.

### 2. Configure your environment variable

Set your local connection string:

```env
DATABASE_URL=postgres://postgres:your_password@localhost:5432/git2post
```

Use your actual credentials and database name.

Add `.env` to `.gitignore`. You can create an `.env.example` with placeholder values.

Remember: Go does not load `.env` files automatically. Export the variable in your terminal or use a package such as `godotenv` for local development.

### 3. Install pgx

```bash
go get github.com/jackc/pgx/v5
```

---

## Part 1 — Create the PostgreSQL connection pool

**Estimated time: 25–35 minutes**

Create:

```text
internal/database/postgres.go
```

Implement:

```go
func NewPostgresPool(ctx context.Context) (*pgxpool.Pool, error)
```

Requirements:

1. Read `DATABASE_URL` using `os.Getenv`.
2. Return a clear error if the variable is missing.
3. Parse the connection configuration with `pgxpool.ParseConfig`.
4. Create a pool with `pgxpool.NewWithConfig`.
5. Configure a reasonable maximum number of connections, such as 10.
6. Ping PostgreSQL to verify connectivity.
7. Close the pool if the ping fails.
8. Return the pool when the connection succeeds.

Do not create a new pool inside an HTTP handler.

**Checkpoint:** Start your application and confirm that it connects to PostgreSQL. If it fails, inspect the connection string, database name, credentials, host, and port.

---

## Part 2 — Create your User model

**Estimated time: 10–15 minutes**

Create or update:

```text
internal/models/user.go
```

Your `users` table contains:

```text
id
name
email
is_active
created_at
```

Create a Go struct that represents the data you want to return from your API.

Requirements:
- Use appropriate Go types.
- Add JSON tags.
- Do not include fields you do not need in the API response.
- Make sure the `Scan()` order matches your SQL `SELECT` order.

Example response shape:

```json
{
  "id": 1,
  "name": "Alex Johnson",
  "email": "alex@example.com",
  "is_active": true
}
```

You may include `created_at` to practice scanning a timestamp into `time.Time`.

---

## Part 3 — Retrieve one user with QueryRow()

**Estimated time: 20–25 minutes**

Implement:

```http
GET /users/{id}
```

Requirements:

1. Read the ID from the URL using the routing approach already used in your project.
2. Validate that the ID is a positive integer.
3. Execute this parameterized query:

```sql
SELECT id, name, email, is_active
FROM users
WHERE id = $1;
```

4. Use `QueryRow()`.
5. Scan the result into a `User` struct.
6. Handle `pgx.ErrNoRows` and return `404 Not Found`.
7. Return `500 Internal Server Error` for unexpected database errors.
8. Return the user as JSON with `Content-Type: application/json`.

Test:
- An existing user ID.
- A user ID that does not exist.
- An invalid ID such as `/users/abc`.
- A non-positive ID such as `/users/0`.

Do not expose raw PostgreSQL errors in the HTTP response.

---

## Part 4 — Retrieve all users with Query()

**Estimated time: 25–30 minutes**

Implement:

```http
GET /users
```

Requirements:

1. Query all users.
2. Use `Query()`.
3. Iterate with `rows.Next()`.
4. Scan each row into a `User` struct.
5. Append each user to a slice.
6. Close the rows with `defer rows.Close()`.
7. Check `rows.Err()` after the loop.
8. Return the slice as JSON.

Use a deterministic order:

```sql
SELECT id, name, email, is_active
FROM users
ORDER BY id;
```

**Important:** Initialize your slice so an empty result returns `[]` instead of `null`, if that is the API behavior you want.

Test the endpoint and verify that Emma is included even though she has no posts or repositories. This endpoint should query `users` directly, not depend on child tables.

---

## Part 5 — Insert a user with Exec()

**Estimated time: 20–25 minutes**

Implement:

```http
POST /users
```

Example request:

```json
{
  "name": "Jordan Lee",
  "email": "jordan@example.com"
}
```

Requirements:

1. Decode the request body into a request struct.
2. Validate that `name` and `email` are not empty.
3. Use `Exec()` with parameterized SQL.
4. Let PostgreSQL generate the identity ID.
5. Return `201 Created` after a successful insert.

Example SQL:

```sql
INSERT INTO users (name, email)
VALUES ($1, $2);
```

For this exercise, you can use `Exec()` and return a success response after the insert.

**Optional improvement:** Use `INSERT ... RETURNING id, name, email, is_active` with `QueryRow()` so the API can return the new user, including its generated ID.

Test:
- A valid new user.
- A request with a missing name.
- A request with a missing email.
- An email that already exists.

For the duplicate email, inspect the PostgreSQL error using `errors.As` and `*pgconn.PgError`. Map SQLSTATE `23505` to `409 Conflict`.

---

## Part 6 — Prevent SQL injection

**Estimated time: 10–15 minutes**

Review every query you wrote today.

For every query that receives client input, verify that:
- The SQL statement uses `$1`, `$2`, etc.
- Values are passed as separate arguments.
- No client-controlled string is concatenated into the SQL statement.

Your code should follow this pattern:

```go
pool.QueryRow(ctx, query, userID)
```

It should not build a query by appending `userID` or `email` to a string.

**Checkpoint:** Be able to explain why parameterized queries prevent SQL injection.

---

## Part 7 — Add context and timeouts

**Estimated time: 10–15 minutes**

Update your database operations to use the HTTP request context:

```go
ctx := r.Context()
```

For at least one endpoint, add a timeout:

```go
ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
defer cancel()
```

Pass this context to your pgx operation.

Be ready to explain:
- What happens when a request is cancelled?
- Why should a database query not run indefinitely?
- Why is `context.Background()` not the best default inside a request handler?

---

## Part 8 — Test your API

**Estimated time: 20–30 minutes**

Use Postman, Bruno, curl, or another API client.

| Request | Expected result |
|---|---|
| `GET /users` | `200 OK`, JSON array |
| `GET /users/1` | `200 OK`, one user |
| `GET /users/99999` | `404 Not Found` |
| `GET /users/abc` | `400 Bad Request` |
| `POST /users` with valid data | `201 Created` |
| `POST /users` with missing fields | `400 Bad Request` |
| `POST /users` with duplicate email | `409 Conflict` |

Use IDs and emails that match your actual database when testing.

---

## Part 9 — Review your implementation

Answer these questions in your own words:

1. Where is the connection pool created?
2. Why is the pool shared by handlers instead of recreated for every request?
3. What is the difference between `Exec()`, `Query()`, and `QueryRow()`?
4. Why does `Scan()` need pointers?
5. Why must you close `rows`?
6. Why should you check `rows.Err()`?
7. How do you distinguish a missing user from a database failure?
8. How are you preventing SQL injection?
9. How does request cancellation reach PostgreSQL?
10. Which database errors should become `400`, `404`, `409`, or `500` responses?

Write short answers. If you cannot explain a decision, revisit the theory before moving on.

---

## Final checklist

- [ ] PostgreSQL connection works from Go.
- [ ] `pgxpool.Pool` is created once during application startup.
- [ ] `GET /users/{id}` works with `QueryRow()`.
- [ ] `GET /users` works with `Query()`.
- [ ] `POST /users` inserts a record using parameterized SQL.
- [ ] `Scan()` correctly maps columns to struct fields.
- [ ] `pgx.ErrNoRows` returns `404`.
- [ ] Duplicate email returns `409`.
- [ ] Rows are closed and iteration errors are checked.
- [ ] Database operations use request contexts.
- [ ] Raw database errors are not exposed to API clients.
- [ ] `.env` is not committed to Git.

## What comes next?

**Day 4 — Repository Pattern + Database Architecture**

You will refactor the database logic and separate responsibilities:

```text
Handler → Service → Repository → PostgreSQL
```

For Day 3, focus on making the connection and queries work. Do not build the complete Day 4 architecture yet.
