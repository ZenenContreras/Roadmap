# Week 7 — Day 2: Database Design, Relationships, and JOINs

## Learning objective

By the end of this lesson, you should be able to design a relational schema, connect tables with primary and foreign keys, choose relationship types, query related records with JOINs, summarize data with aggregate functions, and explain transactions.

**Estimated theory time:** 2.5–3 hours.

## 1. Why database design matters

A relational database stores information in tables, but good design requires deciding which entities exist, which attributes belong to each entity, how entities relate, and how to prevent inconsistent or duplicated data.

For Git2Post, the main entities are users, repositories, posts, and tags. A poor design might repeat a user's email in every post or store multiple tags in one text column. A relational design stores each entity once and connects records with keys.

- **Entity:** a thing the application stores, such as a user or post.
- **Attribute:** a property of an entity, such as a user's email.
- **Row:** one record.
- **Column:** one attribute for each record.

## 2. Database normalization

Normalization organizes data to reduce unnecessary duplication and prevent update, insertion, and deletion anomalies.

Consider this table:

| post_id | post_title | author_name | author_email |
|---|---|---|---|
| 1 | My first post | Alex | alex@example.com |
| 2 | Learning Go | Alex | alex@example.com |
| 3 | React patterns | Sam | sam@example.com |

The author's information is repeated. If Alex changes email, multiple rows must be updated. If you delete Alex's only post, you may also lose the only stored copy of Alex's information.

A better design separates users and posts:

```sql
CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE
);

CREATE TABLE posts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id)
);
```

### First Normal Form (1NF)

A table is in 1NF when each field contains one atomic value and there are no repeating groups.

Bad design: storing `go, backend, programming` in one `tags` column. Searching, validating, and relating individual tags becomes difficult. Use a tags table and a junction table instead.

### Second Normal Form (2NF)

A table is in 2NF when it is in 1NF and every non-key attribute depends on the whole candidate key, not just part of a composite key.

For example, if `(student_id, course_id)` is the primary key but `student_name` depends only on `student_id`, that is a partial dependency. Store student details in a separate `students` table.

### Third Normal Form (3NF)

A table is in 3NF when it is in 2NF and non-key attributes do not depend on other non-key attributes.

For example, if an employees table stores both `department_id` and `department_name`, the department name depends on the department ID. A separate `departments` table is usually better.

### Functional dependency

A functional dependency means one attribute (or set of attributes) determines another:

```text
user_id -> name, email
```

A given `user_id` determines one user's name and email.

Normalization is not about splitting every table as much as possible. It is about reliable data with minimal unnecessary duplication. Denormalization can be useful later for performance, but it should be deliberate.

## 3. Primary keys and foreign keys

### Primary Key (PK)

A primary key uniquely identifies a row. It cannot be `NULL`, and its value must be unique.

```sql
CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE
);
```

A table has one primary key constraint, although that key can contain multiple columns.

### Foreign Key (FK)

A foreign key references a candidate key—usually the primary key—in another table. It enforces referential integrity.

```sql
CREATE TABLE posts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    user_id BIGINT NOT NULL,
    CONSTRAINT fk_posts_user
        FOREIGN KEY (user_id) REFERENCES users(id)
);
```

A post cannot reference a user ID that does not exist. In a one-to-many relationship, the foreign key belongs on the **many side**. One user can create many posts, so `posts.user_id` references `users.id`.

### Composite primary key

A composite key contains multiple columns:

```sql
CREATE TABLE post_tags (
    post_id BIGINT NOT NULL REFERENCES posts(id),
    tag_id BIGINT NOT NULL REFERENCES tags(id),
    PRIMARY KEY (post_id, tag_id)
);
```

The pair prevents the same tag from being attached to the same post more than once.

### UNIQUE versus PRIMARY KEY

- A table has one primary key constraint; it is the main row identifier and cannot contain `NULL`.
- A table can have multiple `UNIQUE` constraints.
- PostgreSQL's default `UNIQUE` behavior allows multiple `NULL` values, so add `NOT NULL` when a value is required.

### Foreign-key actions

```sql
FOREIGN KEY (user_id)
REFERENCES users(id)
ON DELETE CASCADE
```

Common actions:

- `ON DELETE CASCADE`: deleting the parent also deletes dependent child rows.
- `ON DELETE SET NULL`: sets the child foreign key to `NULL`; that column must allow `NULL`.
- `ON DELETE RESTRICT` / `NO ACTION`: prevents a deletion that would leave invalid references (their timing behavior differs).
- `ON UPDATE CASCADE`: propagates an updated referenced key.

Use cascading deletes carefully. Deleting a user and all their posts may or may not be appropriate depending on retention and auditing requirements.

## 4. Relationship types

### One-to-One (1:1)

One row in A is associated with at most one row in B, and vice versa. Example: one user has one profile.

```sql
CREATE TABLE user_profiles (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE REFERENCES users(id),
    bio TEXT,
    avatar_url TEXT
);
```

`UNIQUE(user_id)` is what prevents multiple profiles for the same user.

### One-to-Many (1:N)

One row in A can be associated with many rows in B, while each row in B belongs to one row in A. Examples: one user has many posts or repositories.

```sql
CREATE TABLE repositories (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    name VARCHAR(150) NOT NULL,
    github_url TEXT NOT NULL
);
```

The foreign key is on the many side: `repositories.user_id`.

### Many-to-Many (M:N)

Many posts can have many tags, and each tag can be used by many posts. Relational databases model this with a **junction table**:

```sql
CREATE TABLE tags (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
);

CREATE TABLE post_tags (
    post_id BIGINT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    tag_id BIGINT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);
```

Each row in `post_tags` represents one association between a post and a tag.

| Relationship | Typical implementation |
|---|---|
| One-to-one | Foreign key with a `UNIQUE` constraint |
| One-to-many | Foreign key on the many side |
| Many-to-many | Junction table with two foreign keys |

## 5. SQL JOINs

A JOIN combines rows from multiple tables using a related column.

### INNER JOIN

Returns only rows with a match in both tables.

```sql
SELECT p.id, p.title, u.name AS author_name
FROM posts AS p
INNER JOIN users AS u ON p.user_id = u.id;
```

### LEFT JOIN

Returns every row from the left table and matching rows from the right. If no match exists, right-side columns are `NULL`.

```sql
SELECT u.id, u.name, p.title
FROM users AS u
LEFT JOIN posts AS p ON p.user_id = u.id;
```

This includes users with no posts. To find only those users:

```sql
SELECT u.id, u.name
FROM users AS u
LEFT JOIN posts AS p ON p.user_id = u.id
WHERE p.id IS NULL;
```

### RIGHT JOIN

Returns every row from the right table and matching rows from the left. Unmatched left-side columns are `NULL`.

```sql
SELECT u.name, p.title
FROM users AS u
RIGHT JOIN posts AS p ON p.user_id = u.id;
```

A RIGHT JOIN can usually be rewritten as a LEFT JOIN by swapping table order. Many teams prefer LEFT JOIN for consistency.

### FULL OUTER JOIN

Returns matched rows plus unmatched rows from both sides.

```sql
SELECT u.name, p.title
FROM users AS u
FULL OUTER JOIN posts AS p ON p.user_id = u.id;
```

This is useful for reconciliation and comparison, but less common in ordinary application queries.

### Aliases and multiple joins

Aliases make queries shorter. Qualify columns such as `id` when multiple tables contain a column with the same name.

```sql
SELECT p.id, p.title, t.name AS tag_name
FROM posts AS p
INNER JOIN post_tags AS pt ON pt.post_id = p.id
INNER JOIN tags AS t ON t.id = pt.tag_id
ORDER BY p.id, t.name;
```

A post with multiple tags appears in multiple result rows—one per matching tag. This is expected.

| JOIN | Result |
|---|---|
| `INNER JOIN` | Only matching rows |
| `LEFT JOIN` | All left rows, plus matching right rows |
| `RIGHT JOIN` | All right rows, plus matching left rows |
| `FULL OUTER JOIN` | All rows from both sides, matched where possible |

## 6. Aggregate functions, GROUP BY, and HAVING

Aggregate functions calculate a value across multiple rows:

- `COUNT(*)`: counts rows.
- `SUM(column)`: adds values.
- `AVG(column)`: calculates an average.
- `MIN(column)`: finds the minimum.
- `MAX(column)`: finds the maximum.

Example: count posts per user, including users with zero posts.

```sql
SELECT u.id, u.name, COUNT(p.id) AS post_count
FROM users AS u
LEFT JOIN posts AS p ON p.user_id = u.id
GROUP BY u.id, u.name
ORDER BY post_count DESC;
```

Why `COUNT(p.id)` instead of `COUNT(*)`? A LEFT JOIN produces a row for a user with no posts, but `p.id` is `NULL`. `COUNT(p.id)` ignores `NULL` and returns zero.

`GROUP BY` groups rows so aggregate functions can calculate one result per group. Non-aggregated selected columns generally need to be grouped (PostgreSQL also recognizes functional dependency on grouped primary keys).

### WHERE versus HAVING

- `WHERE` filters individual rows **before** grouping.
- `HAVING` filters groups **after** aggregation.

Example: users with at least three posts.

```sql
SELECT u.id, u.name, COUNT(p.id) AS post_count
FROM users AS u
INNER JOIN posts AS p ON p.user_id = u.id
GROUP BY u.id, u.name
HAVING COUNT(p.id) >= 3;
```

## 7. Transactions and ACID

A transaction groups database operations into one logical unit. Either all operations succeed together, or you can roll them back.

```sql
BEGIN;

INSERT INTO users (name, email)
VALUES ('Jordan', 'jordan@example.com')
RETURNING id;

-- Use the returned ID for a related operation.

COMMIT;
```

If an operation fails and you want to cancel the transaction:

```sql
ROLLBACK;
```

- `COMMIT` makes the changes permanent.
- `ROLLBACK` discards uncommitted changes.

### ACID

- **Atomicity:** all operations succeed, or none do.
- **Consistency:** a transaction preserves database rules and constraints.
- **Isolation:** concurrent transactions are protected according to the configured isolation level.
- **Durability:** committed changes survive failures according to the database's durability guarantees.

Use transactions when multiple operations are logically connected and partial success would leave inconsistent application state. Keep transactions focused and reasonably short.

## 8. Git2Post relational model

A simplified model:

- `users`: account information.
- `user_profiles`: optional profile, one-to-one with users.
- `repositories`: repositories owned by users, one-to-many.
- `posts`: generated content authored by users, one-to-many.
- `tags`: reusable tags.
- `post_tags`: many-to-many connection between posts and tags.

```text
users
  |---- user_profiles       (one-to-one)
  |---- repositories        (one-to-many)
  |---- posts               (one-to-many)
             |
             |---- post_tags ---- tags
                    (many-to-many)
```

Store a repository's `user_id` rather than repeating the user's name or email. Store each tag once and connect it to posts through `post_tags`.

## 9. Common mistakes

1. Putting multiple values in one column instead of using related rows.
2. Putting a one-to-many foreign key on the wrong side.
3. Forgetting `UNIQUE` on a one-to-one foreign key.
4. Using INNER JOIN when unmatched left-side rows must be preserved.
5. Using `COUNT(*)` carelessly with a LEFT JOIN; count a non-nullable child column instead.
6. Filtering aggregate results with WHERE instead of HAVING.
7. Using `ON DELETE CASCADE` without considering data retention.
8. Forgetting to roll back a failed multi-step transaction.

## 10. Knowledge check

Answer these without simply memorizing definitions:

1. What problem does normalization solve?
2. What is the difference between 1NF, 2NF, and 3NF?
3. What is the difference between a primary key and a foreign key?
4. Why does a one-to-many relationship place the foreign key on the many side?
5. Why does a one-to-one relationship usually need a UNIQUE foreign key?
6. Why is a junction table needed for many-to-many?
7. What is the difference between INNER JOIN and LEFT JOIN?
8. How can you find users who have no posts?
9. What is the difference between WHERE and HAVING?
10. What do the four ACID properties mean?

## Completion standard

You are ready for Day 3 when you can design the Git2Post tables for users, posts, repositories, and tags; explain their relationships; write INNER JOIN and LEFT JOIN queries; aggregate records with GROUP BY and HAVING; and explain when a transaction is necessary.

**Next:** Day 3 connects PostgreSQL to your Go API using `pgx`, replacing in-memory data with persistent storage.
