// http, validacion de request, status y JSON

package handlers

import (
	"encoding/json"
	"git2post/internal/models"
	"git2post/internal/services"
	"net/http"
	"strconv"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostHandler struct{
	Pool *pgxpool.Pool
}

func (h PostHandler) GetPosts(w http.ResponseWriter, r *http.Request) {

	posts, err := services.GetPosts(r.Context(), h.Pool)

	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"INTERNAL_ERROR",
			"Could not retrieve the Posts",
		)
		return		
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(posts)
}


func (h PostHandler) GetPostByUserId (w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {

		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PATH_VALUE",
			"Invalid Path value",
		)
		return
	}

	posts, err := services.GetPostsByUserId(r.Context(), h.Pool, id)

	if err != nil {
		WriteError(
			w,
			http.StatusNotFound,
			"NOT_FOUND",
			"This user doesn't have any post",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(posts)

}


func (h PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PATH_VALUE",
			"invalid path Value",
		)
		return
	}

	err = services.DeletePostById(r.Context(), h.Pool, id)

	if err != nil {
		WriteError(
			w,
			http.StatusNotFound,
			"POST_NOT_FOUND",
			"Post not found",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)

}


func (h PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {

	var post models.Post

	err := json.NewDecoder(r.Body).Decode(&post)

	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_BODY",
			"Invalid body",
		)
		return
	}

	createdPost, err := services.CreatePost(r.Context(), h.Pool, post)

	if err != nil {
		WriteError(
			w,
			http.StatusInternalServerError,
			"CREATED_FAILED",
			"There was an error creating the post",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(createdPost)
}

func (h PostHandler) GetPostByID (w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.PathValue("id"))

	if err!= nil || id <= 0 {
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PATH_VALUE",
			"Invalid Path value",
		)
		return
	}

	post, err := services.GetPostByID(r.Context(), h.Pool, id)

	if err != nil {
		WriteError(
			w,
			http.StatusNotFound,
			"NOT_FOUND",
			"This Post doesn't exist",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(post)

}
