// logica de negocio
package services

import (
	"errors"
	"git2post/internal/models"
)

var posts = []models.Post{
	{ID: 1, Content: "Learning Go 1"},
	{ID: 2, Content: "Learning Go 2"},
	{ID: 3, Content: "Learning Go 3"},
}

func GetPost() []models.Post {
	return posts
}

func GetPostById(id int) (models.Post, error) {
	for _, post := range posts {
		if post.ID == id {
			return post, nil
		}
	}

	return models.Post{}, errors.New("Post not found")
}

func DeletePostById(id int) error {

	for i, post := range posts {
		if post.ID == id {
			posts = append(posts[:i], posts[i+1:]...)
			return nil
		}
	}

	return errors.New("Post not found")

}

func CreatePost(content string) models.Post {

	newPost := models.Post{
		ID:      len(posts) + 1,
		Content: content,
	}

	posts = append(posts, newPost)

	return newPost
}
