// http, validacion de request, status y JSON

package handlers

import (
	"encoding/json"
	"git2post/services"
	"net/http"
	"strconv"
)

func GetPostsHandler(w http.ResponseWriter, r *http.Request) {

	posts := services.GetPost()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(posts)
}

func GetPost(w http.ResponseWriter, r *http.Request) {

	idText := r.PathValue("id")

	id, err := strconv.Atoi(idText)

	if err != nil || id <= 0 {
		http.Error(
			w,
			"Invalid Path Value",
			http.StatusBadRequest,
		)
		return
	}

	post, err := services.GetPostById(id)

	if err != nil {
		http.Error(
			w,
			"Post not found",
			http.StatusNotFound,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(post)

}

func DeletePost (w http.ResponseWriter, r *http.Request) {

	idText := r.PathValue("id")

	id, err := strconv.Atoi(idText) 

	if err != nil || id <= 0{
		http.Error(
			w,
			"invalid path Value",
			http.StatusBadRequest,
		)
		return
	}

	post, err := services.GetPostById(id)

	if err != nil {
		http.Error(
			w,
			"Id Not Found",
			http.StatusNotFound,
		)
		return
	}

	err = services.DeletePostById(post.ID)

	if err != nil {
		http.Error(
			w,
			"Post not found",
			http.StatusNotFound,
		)
		return
	}


	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)

}