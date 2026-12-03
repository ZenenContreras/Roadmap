# Week 7 — Day 2: Database Design, Relationships, and JOINs

## Goal

Apply relational database design to Git2Post. Extend the database from Day 1, create relationships, query related records with JOINs, summarize data, and practice transactions.

**Estimated practice time:** 3–4 hours.

## Before you start

- Make sure PostgreSQL is running.
- Use the `git2post` database created on Day 1.
- Make sure you have the `users` and `posts` tables from Day 1.
- Use `psql`, pgAdmin, DBeaver, or a PostgreSQL extension in VS Code.

If you no longer have the Day 1 database, recreate it first. Do not connect Go to PostgreSQL yet; that is Day 3.

---

## Part 1 — Inspect your existing schema

1. Connect to `git2post`.
2. Inspect the columns and constraints of `users` and `posts`.
3. Verify that `posts` has a `user_id` foreign key referencing `users(id)`.
4. If `posts` does not have `user_id`, add it:

```sql
ALTER TABLE posts
ADD COLUMN user_id BIGINT;
```

Then add the foreign key:

```sql
ALTER TABLE posts
ADD CONSTRAINT fk_posts_user
FOREIGN KEY (user_id) REFERENCES users(id);
```

If `posts` already contains rows, assign valid user IDs before making `user_id` NOT NULL. Do not add NOT NULL until every existing post has a valid author.

**Checkpoint:** Explain why `user_id` belongs in `posts` rather than storing a list of post IDs in `users`.

---

## Part 2 — Create the remaining Git2Post tables

Create a `repositories` table with:
- `id`: generated primary key.
- `user_id`: required foreign key referencing `users(id)`.
- `name`: required string, maximum 150 characters.
- `github_url`: required text.
- `created_at`: timestamp with time zone, defaulting to the current timestamp.

Create a `user_profiles` table with:
- `id`: generated primary key.
- `user_id`: required foreign key referencing `users(id)`.
- `bio`: optional text.
- `avatar_url`: optional text.
- `user_id` must be unique so one user cannot have multiple profiles.

Create a `tags` table with:
- `id`: generated primary key.
- `name`: required string, maximum 50 characters.
- `name` must be unique.

Create a `post_tags` junction table with:
- `post_id`: required foreign key referencing `posts(id)`.
- `tag_id`: required foreign key referencing `tags(id)`.
- A composite primary key made from `(post_id, tag_id)`.
- Consider whether deleting a post or tag should delete its association rows. If you choose `ON DELETE CASCADE`, be ready to explain why it is appropriate here.

**Checkpoint:** Identify which table implements each relationship: User → Profile, User → Repositories, User → Posts, and Posts ↔ Tags.

---

## Part 3 — Insert relational sample data

Insert enough data to make your JOIN queries meaningful.

Minimum dataset:
- 4 users.
- 6 posts, distributed across users. At least one user must have no posts.
- 4 repositories, distributed across users. At least one user must have no repositories.
- 4 tags, such as `go`, `backend`, `react`, and `career`.
- At least 7 rows in `post_tags`, with some posts having multiple tags and some tags used by multiple posts.
- At least 2 user profiles.

Use `INSERT INTO ... RETURNING id` when you need generated IDs. Use the actual IDs returned by PostgreSQL when inserting related records; do not assume IDs start at 1.

Example:

```sql
INSERT INTO users (name, email)
VALUES ('Taylor', 'taylor@example.com')
RETURNING id;
```

Use the returned ID when creating that user's posts or repositories.

**Checkpoint:** Try inserting a post with a `user_id` that does not exist. Confirm PostgreSQL rejects it. Explain which constraint protects the database.

---

## Part 4 — Practice normalization and relationship design

For each design, explain what is wrong and how you would improve it.

### Exercise 4.1 — Repeated author information

A `posts` table stores:

```text
id, title, content, author_name, author_email
```

Tasks:
1. Explain the redundancy.
2. Describe update, insertion, or deletion anomalies it could cause.
3. Redesign it using a `users` table and a foreign key.

### Exercise 4.2 — Multiple tags in one field

A `posts` table stores `"Go, Backend, Programming"` in a single `tags` column.

Tasks:
1. Explain why this is not a good relational design.
2. Design `tags` and `post_tags`.
3. Explain why `post_tags` needs a composite key or another uniqueness rule.

### Exercise 4.3 — One-to-one profile

A `user_profiles` table has a `user_id` foreign key but no uniqueness constraint.

Tasks:
1. Explain why this does not enforce one-to-one.
2. Identify the missing constraint.
3. Explain what relationship the schema would allow without it.

---

## Part 5 — Write JOIN queries

Write each query and verify its result against your sample data.

### Exercise 5.1 — Posts with their authors

Return post ID, post title, author name, and author email. Use `INNER JOIN`.

### Exercise 5.2 — All users and their posts

Return every user, including users with no posts. Return user ID, user name, post ID, and post title. Use `LEFT JOIN`.

### Exercise 5.3 — Users without posts

Return only users who have no posts. Hint: use `LEFT JOIN` and check for `NULL` on the posts side.

### Exercise 5.4 — Posts and their tags

Return post ID, post title, and tag name. Join `posts`, `post_tags`, and `tags`. A post with multiple tags should appear in multiple result rows.

### Exercise 5.5 — Repositories and owners

Return repository name, GitHub URL, owner's name, and owner's email. Join `repositories` with `users`.

### Exercise 5.6 — Users and optional profiles

Return every user and their profile bio, including users without a profile. Choose the appropriate JOIN for optional profile information.

### Exercise 5.7 — Compare JOIN types

Using tables with matching and unmatched records, run `INNER JOIN`, `LEFT JOIN`, `RIGHT JOIN`, and `FULL OUTER JOIN`.

For each query, write one sentence explaining which rows are preserved.

**Checkpoint:** Explain why a JOIN can return more rows than the original table.

---

## Part 6 — Aggregate functions and grouping

### Exercise 6.1 — Number of posts per user

Return each user and their post count. Include users with zero posts. Sort from highest to lowest post count.

### Exercise 6.2 — Published posts per user

Return each user and the number of published posts. Include users with zero published posts. Review how a condition in the `ON` clause differs from a condition in the `WHERE` clause when using a LEFT JOIN.

### Exercise 6.3 — User with the most posts

Return the user or users with the highest number of posts. Use `GROUP BY` and `ORDER BY`. Consider how you would handle ties.

### Exercise 6.4 — Repositories per user

Return each user and the number of repositories they own, including users with zero repositories.

### Exercise 6.5 — Tag usage

Return each tag and the number of posts using it. Sort by the most-used tag first.

### Exercise 6.6 — WHERE versus HAVING

Write a query that:
1. Filters out unpublished posts before grouping.
2. Groups posts by user.
3. Returns only users who have at least two published posts.

Explain which condition belongs in `WHERE` and which belongs in `HAVING`.

---

## Part 7 — Transactions

Practice a transaction that creates a user and a related post.

### Exercise 7.1 — Successful transaction

1. Start a transaction.
2. Insert a new user.
3. Use the generated user ID to insert a post for that user.
4. Commit the transaction.
5. Verify that both records exist.

Use `RETURNING id` to obtain the generated ID.

### Exercise 7.2 — Rollback

Repeat the process, but deliberately make the second operation fail—for example, by violating a constraint.

1. Start a transaction.
2. Insert a new user.
3. Execute an invalid post insert.
4. Observe the transaction's failed state.
5. Roll back.
6. Verify that the user inserted in the transaction was not persisted.

### Exercise 7.3 — Explain ACID

In your own words, explain how transactions relate to:
- Atomicity.
- Consistency.
- Isolation.
- Durability.

You do not need to simulate a crash or concurrent transactions. Focus on what each property guarantees.

---

## Part 8 — Git2Post mini challenge

Build and query a small relational model that supports Git2Post's core data.

### Requirements

Your database must support:
- Users with optional profile information.
- Users with multiple GitHub repositories.
- Users with multiple generated posts.
- Posts with multiple tags.
- Tags shared by multiple posts.

Write these five queries:

1. Show all posts with their author's name.
2. Show all users and their number of repositories, including users with none.
3. Show all posts with their tags.
4. Find users who have not generated any posts.
5. Find the three most-used tags.

### Design explanation

Write 5–10 sentences covering:
- The entities you created.
- The relationship type between each pair of related entities.
- Where you placed each foreign key and why.
- Why `post_tags` is necessary.
- Where you used `UNIQUE`, `NOT NULL`, and `ON DELETE` rules.

The goal is a correct relational model and accurate SQL queries, not a production-ready schema.

---

## Part 9 — Conceptual review

Answer without looking at the theory file:

1. What is data redundancy?
2. What are the goals of normalization?
3. What is the main idea behind 1NF?
4. What kind of dependency does 2NF address?
5. What kind of dependency does 3NF address?
6. What is referential integrity?
7. Why does a one-to-many relationship place the foreign key on the many side?
8. How do you enforce a one-to-one relationship?
9. What is a junction table?
10. What does an INNER JOIN return?
11. What does a LEFT JOIN preserve?
12. How do you find records with no matching row?
13. What is the difference between WHERE and HAVING?
14. Why might `COUNT(child.id)` be more appropriate than `COUNT(*)` after a LEFT JOIN?
15. What does a transaction protect you from?

---

## Completion checklist

- [ ] I can explain why normalization matters and describe 1NF, 2NF, and 3NF.
- [ ] I can distinguish primary keys, foreign keys, unique constraints, and composite keys.
- [ ] I can model one-to-one, one-to-many, and many-to-many relationships.
- [ ] I created the Git2Post relational tables.
- [ ] I can write INNER JOIN and LEFT JOIN queries.
- [ ] I can find users without posts.
- [ ] I can join posts to tags through a junction table.
- [ ] I can use COUNT, GROUP BY, and HAVING.
- [ ] I understand the difference between WHERE and HAVING.
- [ ] I can demonstrate COMMIT and ROLLBACK.
- [ ] I can explain the four ACID properties.

## Time estimate

| Activity | Estimated time |
|---|---:|
| Inspect and extend the Day 1 schema | 15–25 min |
| Create tables and relationships | 30–45 min |
| Insert sample data | 25–40 min |
| Normalization and relationship exercises | 20–30 min |
| JOIN exercises | 35–50 min |
| Aggregation exercises | 25–35 min |
| Transactions and mini challenge | 30–45 min |
| **Total** | **3–4 hours** |

Take breaks if needed. It is better to understand why each relationship and query works than to finish quickly.

**Next:** Day 3 — connect PostgreSQL to your Go API using `pgx`, configure connection pooling, execute queries, scan results, and handle database errors.
