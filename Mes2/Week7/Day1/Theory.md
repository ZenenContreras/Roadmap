# Week 7 — Day 1: PostgreSQL Fundamentals + SQL

## Learning objective

Understand relational databases, PostgreSQL, and the SQL operations used to create tables and manage records. By the end, you should be able to create the first Git2Post database, define its initial tables, and perform basic CRUD operations.

**Estimated theory time: 2–3 hours.**

## 1. What is a database?

A database is an organized system for storing, querying, modifying, and managing information.

Git2Post needs to store users, posts generated from GitHub activity, and repositories associated with each user. You could keep data in Go slices temporarily, but that data disappears when the program stops. A database provides persistent storage.

A **Database Management System (DBMS)** is software used to create and manage databases. PostgreSQL is a relational DBMS. Your Go application communicates with the PostgreSQL server and sends SQL instructions; it does not need to manipulate database files directly.

## 2. What is a relational database?

A relational database organizes information into **tables**. Each table represents an entity or concept.

- **Columns** describe attributes.
- **Rows** represent individual records.
- **Cells** contain values.

Example:

| id | name | email |
|---|---|---|
| 1 | Ana | ana@example.com |
| 2 | Luis | luis@example.com |

Tables can be connected through keys. For example, a post can reference the user who created it. We will study relationships in detail on Day 2.

## 3. PostgreSQL

[PostgreSQL](https://www.postgresql.org/) is an open-source relational database management system known for reliability, consistency, and extensive SQL support.

Know these terms:

- **PostgreSQL server:** receives connections and executes database operations.
- **Database:** a logical collection of objects for an application or domain.
- **Schema:** a namespace inside a database that organizes tables and other objects. PostgreSQL commonly uses the `public` schema by default.
- **Table:** a structure that stores records.
- **SQL:** the language used to define, query, and modify data.

SQL is a language; PostgreSQL is a database system that executes SQL. MySQL and SQL Server also use SQL, with some differences in syntax and features.

## 4. Fundamental data types

| Type | Purpose | Example |
|---|---|---|
| `INTEGER` | Whole numbers | `25` |
| `BIGINT` | Whole numbers with a larger range | `9000000000` |
| `VARCHAR(n)` | Text with a maximum length | `VARCHAR(120)` |
| `TEXT` | Text without a small predefined length limit | A post body |
| `BOOLEAN` | True or false | `TRUE` |
| `DATE` | Date without time | `2026-12-01` |
| `TIMESTAMP` | Date and time without time-zone information | `2026-12-01 14:30:00` |
| `TIMESTAMPTZ` | Date and time with time-zone handling | `2026-12-01 14:30:00+00` |
| `UUID` | Universally unique identifier | `a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11` |

### VARCHAR vs TEXT

Both store text. `VARCHAR(120)` enforces a maximum length of 120 characters, while `TEXT` does not require that limit. In PostgreSQL, there is generally no significant performance advantage to choosing `VARCHAR` over `TEXT`.

### INTEGER vs BIGINT

`INTEGER` is usually enough for moderate numeric ranges. `BIGINT` supports a much larger range. Choose based on the values your application needs to store.

### TIMESTAMP vs TIMESTAMPTZ

For events representing a real point in time—such as when a post was created—`TIMESTAMPTZ` is often appropriate. PostgreSQL stores the instant and displays it according to the session's time zone.

## 5. Create a database: CREATE DATABASE

```sql
CREATE DATABASE git2post;
```

After creating it, connect to it before creating tables. In `psql`:

```sql
\c git2post
```

`\c` is a `psql` command, not standard SQL. In pgAdmin, select the database and open its Query Tool.

## 6. Create tables: CREATE TABLE

```sql
CREATE TABLE users (
    id INTEGER,
    name VARCHAR(100),
    email VARCHAR(150)
);
```

This creates three columns, but it does not yet enforce important data rules. A more useful version is:

```sql
CREATE TABLE users (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(150) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

- `GENERATED ALWAYS AS IDENTITY`: PostgreSQL generates the identifier.
- `PRIMARY KEY`: uniquely identifies each row and cannot be null.
- `NOT NULL`: requires a value.
- `UNIQUE`: prevents duplicate values in that column.
- `DEFAULT CURRENT_TIMESTAMP`: uses the current date and time if no value is supplied.

## 7. Constraints

A **constraint** is a rule PostgreSQL enforces to protect data integrity.

### NOT NULL

```sql
name VARCHAR(100) NOT NULL
```

A value must be provided.

### UNIQUE

```sql
email VARCHAR(150) UNIQUE
```

Two rows cannot have the same email.

### DEFAULT

```sql
is_published BOOLEAN DEFAULT FALSE
```

If no value is supplied, PostgreSQL uses `FALSE`.

### CHECK

```sql
age INTEGER CHECK (age >= 18)
```

The value must satisfy the condition.

### PRIMARY KEY

```sql
id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY
```

Uniquely identifies every row. A table has one primary key, which can consist of one or more columns.

### FOREIGN KEY — introduction

```sql
user_id INTEGER REFERENCES users(id)
```

A foreign key connects a column to a key in another table and protects referential integrity. We will cover relationships and foreign keys in detail on Day 2.

## 8. Insert data: INSERT INTO

```sql
INSERT INTO users (name, email)
VALUES ('Ana', 'ana@example.com');
```

Insert multiple rows in one statement:

```sql
INSERT INTO users (name, email)
VALUES
    ('Luis', 'luis@example.com'),
    ('Marta', 'marta@example.com');
```

We omit `id` and `created_at` because PostgreSQL generates them according to the table definition. Specifying column names makes an `INSERT` clearer and avoids relying on column order.

## 9. Query data: SELECT

```sql
SELECT * FROM users;
```

The asterisk selects every column. To select specific columns:

```sql
SELECT name, email
FROM users;
```

### WHERE

Filters rows based on a condition:

```sql
SELECT *
FROM users
WHERE name = 'Ana';
```

Other common operators:

```sql
-- Not equal
WHERE name <> 'Ana'

-- Comparisons
WHERE id > 10
WHERE id <= 20

-- Multiple conditions
WHERE id > 1 AND name = 'Luis'

-- Match one of several values
WHERE name IN ('Ana', 'Marta')
```

### ORDER BY

Sorts results:

```sql
SELECT *
FROM users
ORDER BY created_at DESC;
```

- `ASC`: ascending.
- `DESC`: descending.

### LIMIT

Restricts the number of returned rows:

```sql
SELECT *
FROM users
ORDER BY id DESC
LIMIT 5;
```

This is useful when a table grows and you do not want to retrieve every record at once.

## 10. Update data: UPDATE

```sql
UPDATE users
SET name = 'Ana Maria'
WHERE id = 1;
```

**Warning:** without `WHERE`, every row in the table will be updated.

Before updating, check which rows match:

```sql
SELECT *
FROM users
WHERE id = 1;
```

Then run the update and query again to verify the change.

## 11. Delete data: DELETE

```sql
DELETE FROM users
WHERE id = 1;
```

**Warning:** without `WHERE`, every row in the table will be deleted.

Do not confuse:

- `DELETE`: removes rows.
- `DROP TABLE`: removes the table and its structure.
- `TRUNCATE`: removes all rows efficiently while keeping the table structure.

Always verify which records a destructive operation will affect.

## 12. Indexes — introduction

An index is an auxiliary data structure PostgreSQL can use to find rows without scanning the entire table. Think of the index at the back of a book: it helps you find a topic without reading every page.

```sql
CREATE INDEX idx_users_email
ON users(email);
```

Indexes can help with columns frequently used in search conditions, joins, or sorting, depending on the query and table size.

However, indexes have costs:

- They use additional storage.
- They can make `INSERT`, `UPDATE`, and `DELETE` slower because the index must also be maintained.
- Not every index helps every query.

Today, focus on their purpose and trade-offs, not advanced optimization.

## 13. Common PostgreSQL errors

| Error | Likely cause |
|---|---|
| `relation does not exist` | The table does not exist, or you are connected to another database/schema |
| `duplicate key value violates unique constraint` | You attempted to insert a duplicate unique value |
| `null value violates not-null constraint` | You omitted a required value |
| `syntax error` | The SQL statement has invalid syntax |
| `database does not exist` | The database name is incorrect or it has not been created |

Read the complete error message. PostgreSQL often identifies the table or constraint responsible.

## 14. How this connects to Go

Today, work directly with PostgreSQL and SQL, without Go. Separate the learning into two steps:

1. Learn to create and query data directly in the database.
2. Later, execute those same operations from Go using `pgx`.

For example:

```sql
SELECT id, name, email
FROM users
WHERE id = 1;
```

Later, a Go repository will execute this query. A handler should not need to know SQL implementation details.

## 15. Concept review

Before starting the practice, make sure you can explain in your own words:

- What a relational database is.
- The difference between PostgreSQL and SQL.
- What a database, table, row, and column are.
- When to use `INTEGER`, `TEXT`, `BOOLEAN`, and `TIMESTAMPTZ`.
- What `PRIMARY KEY`, `NOT NULL`, `UNIQUE`, and `DEFAULT` do.
- How `CREATE TABLE`, `INSERT`, `SELECT`, `UPDATE`, and `DELETE` work.
- What `WHERE`, `ORDER BY`, and `LIMIT` do.
- What an index is and what its trade-offs are.

### Completion standard

Do not move on just because you finished reading. You should be able to write simple SQL queries without copying examples and explain what each part does.

