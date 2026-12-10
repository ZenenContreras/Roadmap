// logica de negocio
package services

import (
	"context"
	"git2post/internal/models"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)


func GetPosts(ctx context.Context, pool *pgxpool.Pool) ([]models.Post, error) {

	var posts []models.Post

	rows, err := pool.Query(
		ctx,
		"SELECT id, title, content, is_published, created_at, user_id FROM posts order by Id",
	)

	if err != nil {
		log.Printf("DATABASE QUERY ERROR: %v", err)
		return nil, err
	}

	defer rows.Close()

	for rows.Next(){
		var post models.Post

		err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.Is_published,
			&post.Created_at,
			&post.User_id,
		)

		if err != nil {
			log.Printf("DATABASE QUERY ERROR: %v", err)
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		log.Printf("DATABASE QUERY ERROR: %v", err)
		return nil, err
	}

	return posts, nil
}

func GetPostsByUserId(ctx context.Context, pool *pgxpool.Pool, id int) ([]models.Post, error) {
	var posts []models.Post

	rows, err := pool.Query(
		ctx,
		"SELECT id, title, content, is_published, created_at, user_id from posts WHERE user_id = $1 order by created_at DESC",
		id,
	)

	if err != nil {
		log.Printf("DATABASE QUERY ERROR: %v", err)
		return nil, err
	}

	for rows.Next(){
		var post models.Post

		rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.Is_published,
			&post.Created_at,
			&post.User_id,
		)

		if err != nil {
			log.Printf("DATABASE QUERY ERROR: %v", err)
			return nil, err
		}

		posts = append(posts, post)

	}

	if err := rows.Err(); err != nil {
		log.Printf("DATABASE QUERY ERROR: %v", err)
		return nil, err
	}

	return posts, nil
}

func DeletePostById(ctx context.Context, pool *pgxpool.Pool, id int) error{

	tag, err := pool.Exec(
		ctx,
		"DELETE FROM posts where id = $1",
		id,
	)

	if err != nil {
		log.Printf("DATABASE QUERY ERROR: %v", err)
		return err
	}

	log.Println("Rows affected:", tag.RowsAffected())

	return nil
}

func GetPostByID (ctx context.Context, pool *pgxpool.Pool, id int) (models.Post, error){
	var post models.Post

	err := pool.QueryRow(
		ctx, 
		"SELECT * FROM POSTS WHERE id = $1",
		id,
	).Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.Is_published,
		&post.Created_at,
		&post.User_id,
	)

	if err != nil {
		log.Printf("DATABASE QUERY ERROR: %v", err)
		return models.Post{}, err
	}

	return post, nil
}

func CreatePost(ctx context.Context, pool *pgxpool.Pool, Post models.Post) (models.Post, error) {
	var post models.Post

	err := pool.QueryRow(
		ctx,
		"INSERT INTO posts (title, content, is_published, user_id) VALUES($1, $2, $3, $4) RETURNING id, title, content, is_published, created_at, user_id",
		Post.Title,
		Post.Content,
		Post.Is_published,
		Post.User_id,
	).Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.Is_published,
		&post.Created_at,
		&post.User_id,
	)

	if err != nil {
		log.Printf("DATABASE QUERY ERROR: %v", err)
		return models.Post{}, err
	}

	return post, nil
}
