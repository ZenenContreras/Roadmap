# Week 7 — Day 1: PostgreSQL + SQL Practice

## Objective

Create the first Git2Post database and practice fundamental SQL operations directly in PostgreSQL.

By the end, you will have a database named `git2post`, two initial tables (`users` and `posts`), and sample data for your queries.

**Estimated practice time: 2.5–4 hours**, depending on your experience with installation and your chosen tools.

## Requirements

You need:

- PostgreSQL installed and running.
- A SQL client: `psql` or pgAdmin.
- To have read `Week_7_Day_1_Theory_PostgreSQL.md`.

Official references:

- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [PostgreSQL — Getting Started](https://www.postgresql.org/docs/current/tutorial-start.html)
- [pgAdmin Documentation](https://www.pgadmin.org/docs/)

Do not connect Go to PostgreSQL yet. That integration belongs to Day 3.

---

# Part 1 — Set up PostgreSQL

## Exercise 1. Verify the installation

Open `psql` or pgAdmin and connect to your PostgreSQL server.

If you use `psql`, run:

```sql
SELECT version();
```

**Expected result:** PostgreSQL returns the installed version.

If you use pgAdmin, open the Query Tool connected to your server.

## Exercise 2. Create the database

Run:

```sql
CREATE DATABASE git2post;
```

Then connect to `git2post`. In `psql`:

```sql
\c git2post
```

Verify the current database:

```sql
SELECT current_database();
```

**Expected result:** `git2post`.

> `\c` is a `psql` command. In pgAdmin, select the database and open its Query Tool.

---

# Part 2 — Create the tables

Git2Post needs to store users and posts.

## Exercise 3. Create the users table

Create a table named `users` with these columns:

| Column | Type | Rules |
|---|---|---|
| id | INTEGER | Primary key, automatically generated |
| name | VARCHAR(100) | NOT NULL |
| email | VARCHAR(150) | NOT NULL, UNIQUE |
| is_active | BOOLEAN | NOT NULL, DEFAULT TRUE |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP |

Requirements:

- Write the SQL without looking at a solution.
- Use `GENERATED ALWAYS AS IDENTITY` for the ID.
- Do not add extra columns.

Inspect the structure in pgAdmin or with this `psql` command:

```sql
\d users
```

## Exercise 4. Create the posts table

Create a table named `posts` with:

| Column | Type | Rules |
|---|---|---|
| id | INTEGER | Primary key, automatically generated |
| title | VARCHAR(200) | NOT NULL |
| content | TEXT | NOT NULL |
| is_published | BOOLEAN | NOT NULL, DEFAULT FALSE |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT CURRENT_TIMESTAMP |

Do not add `user_id` yet. We will study relationships on Day 2.

Verify that both tables exist.

---

# Part 3 — Insert data

## Exercise 5. Insert users

Insert these three users into `users`:

| name | email | is_active |
|---|---|---|
| Ana Torres | ana@example.com | TRUE |
| Carlos Perez | carlos@example.com | TRUE |
| Laura Gomez | laura@example.com | FALSE |

Requirements:

- Specify column names in the `INSERT`.
- Do not manually insert IDs.
- Do not manually insert `created_at`.
- Insert all three records in a single statement.

Then query all users.

## Exercise 6. Insert posts

Insert these four posts into `posts`:

| title               | content                                       | is_published |
| ------------------- | --------------------------------------------- | ------------ |
| Learning Go         | Today I learned structs and interfaces in Go. | TRUE         |
| PostgreSQL Basics   | Starting to learn relational databases.       | TRUE         |
| My First API        | a                                             | FALSE        |
| Understanding Redis | Exploring caching fundamentals.               | FALSE        |

Requirements:

- Insert all four posts in a single statement.
- Do not manually insert IDs or timestamps.
- Verify that four rows exist.

---

# Part 4 — Query data with SELECT

Write a SQL query for each task.

## Exercise 7. Basic queries

1. Retrieve all users.
2. Retrieve only the `name` and `email` columns from users.
3. Retrieve all posts.
4. Retrieve only the title and creation timestamp of each post.

## Exercise 8. Filter with WHERE

1. Retrieve the user whose email is `ana@example.com`.
2. Retrieve active users.
3. Retrieve inactive users.
4. Retrieve posts that have not been published.
5. Retrieve the post whose title is `Learning Go`.

## Exercise 9. Sort and limit results

1. Retrieve all users ordered by name in ascending order.
2. Retrieve posts ordered from newest to oldest.
3. Retrieve only the first two posts by ascending ID.
4. Retrieve the user with the highest ID.

Use `ORDER BY` and `LIMIT` where appropriate.

---

# Part 5 — Update and delete data

## Exercise 10. UPDATE

Perform these operations:

1. Change `Ana Torres` to `Ana Maria Torres`.
2. Activate `Laura Gomez`'s account.
3. Change `My First API` so that `is_published = TRUE`.
4. Verify the changes with `SELECT` queries.

**Important:** use `WHERE` in every update. Before each `UPDATE`, query the rows you intend to modify.

## Exercise 11. DELETE

1. Insert a temporary user named `Test User` with email `test@example.com`.
2. Verify that the user was inserted.
3. Delete only that user using their email.
4. Verify that the user no longer exists.

Do not delete the other users or posts.

---

# Part 6 — Constraints and errors

Verify that PostgreSQL protects your data.

## Exercise 12. Test UNIQUE

Try to insert another user with this email:

```text
ana@example.com
```

**Question:** What error does PostgreSQL return, and why?

You do not need to modify the table. The goal is to verify that `UNIQUE` works.

## Exercise 13. Test NOT NULL

Try to insert a user without providing a name.

**Question:** Which constraint prevents the operation?

## Exercise 14. Test DEFAULT

Insert a new user by providing only `name` and `email`. Then query the record.

Answer:

- What value did `is_active` receive?
- What value did `created_at` receive?
- Why did you not need to provide those values in the `INSERT`?

Delete this test user when you are done, if you no longer need it.

---

# Part 7 — Indexes: first exploration

## Exercise 15. Create an index

Create an index on the `email` column in `users`. Use this name:

```text
idx_users_email
```

Inspect the table's indexes in pgAdmin or with:

```sql
\d users
```

Answer:

1. What problem is an index intended to solve?
2. Why could indexing `email` be useful?
3. Why would it be a bad idea to create indexes on every column?

You do not need to perform query optimization yet.

---

# Part 8 — Mini challenge: Git2Post

Now solve a challenge without step-by-step instructions.

## Context

Git2Post is starting to store user and post information. We need to query some of this data to display it in the frontend.

Using your tables, complete these tasks:

1. Insert a user named `Daniel Ruiz` with email `daniel@example.com`.
2. Insert three posts with different titles.
3. One post must be published; the other two must remain drafts.
4. Retrieve all published posts.
5. Retrieve all active users.
6. Change one draft post to published.
7. Sort posts by creation timestamp in descending order.
8. Retrieve only the three most recent posts.
9. Delete `Daniel Ruiz` after verifying the record.

**Challenge rule:** solve this without copying queries from the previous exercises. You may refer to the theory file to remember syntax.

---

# Part 9 — Understanding questions

Answer in your own words. Do not copy definitions.

1. What is the difference between SQL and PostgreSQL?
2. What is the difference between a database and a table?
3. What does a row represent, and what does a column represent?
4. What is a primary key used for?
5. What is the difference between `NOT NULL` and `UNIQUE`?
6. What happens if you run an `UPDATE` without `WHERE`?
7. What happens if you run a `DELETE` without `WHERE`?
8. What is the difference between `DELETE` and `DROP TABLE`?
9. Why would we use `TIMESTAMPTZ` to record events?
10. What is an index, and what is one disadvantage of using it?

---

# Completion checklist

Before considering Day 1 complete, verify:

- [x] PostgreSQL is installed and running.
- [x] You created the `git2post` database.
- [x] You created the `users` and `posts` tables.
- [x] You inserted the requested users and posts.
- [x] You used `SELECT`, `WHERE`, `ORDER BY`, and `LIMIT`.
- [x] You performed `UPDATE` and `DELETE` operations correctly.
- [x] You tested `UNIQUE`, `NOT NULL`, and `DEFAULT`.
- [x] You created an index and understand its purpose.
- [x] You completed the mini challenge.
- [x] You answered the understanding questions.

## Expected outcome

You will have an initial PostgreSQL database for Git2Post, containing two tables and sample data.

You will not have connected Go to PostgreSQL yet. We will do that on Day 3, after studying relational database design and table relationships on Day 2.

**Rule:** do not move on to Day 2 until you can write basic SQL operations without constantly relying on examples.
