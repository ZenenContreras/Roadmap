// http, validacion de request, status y JSON

package handlers

import (
	"encoding/json"
	"git2post/services"
	"net/http"
	"strconv"
	"strings"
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

type request struct {
	Content string `json:"content"`
}	

func CreatePost (w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost{
		http.Error(
			w,
			"Method not supported",
			http.StatusMethodNotAllowed,
		)
		return
	}

	var request request

	decoder := json.NewDecoder(r.Body)
	
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&request)

	if err != nil {
		http.Error(
			w,
			"Invalid body",
			http.StatusBadRequest,
		)
		return
	}

	if strings.TrimSpace(request.Content) == "" {
		http.Error(
			w,
			"Content is required",
			http.StatusBadRequest,
		)
		return
	}

	post := services.CreatePost(request.Content)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(post)		
}