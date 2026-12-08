// http, validacion de request, status y JSON

package handlers

import (
	"encoding/json"
	"git2post/internal/services"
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

		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PATH_VALUE",
			"Invalid Path value",
		)
		return
	}

	post, err := services.GetPostById(id)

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
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(post)

}

func DeletePost(w http.ResponseWriter, r *http.Request) {

	idText := r.PathValue("id")

	id, err := strconv.Atoi(idText)

	if err != nil || id <= 0 {
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PATH_VALUE",
			"invalid path Value",
		)
		return
	}

	err = services.DeletePostById(id)

	if err != nil {
		WriteError(
			w,
			http.StatusNotFound,
			"POST_NOT_FOUND",
			"Post not found",
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

type request struct {
	Content string `json:"content"`
}

func CreatePost(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		WriteError(
			w,
			http.StatusMethodNotAllowed,
			"METHOD_NOT_SUPPORTED",
			"Method not supported",
		)
		return
	}

	var request request

	decoder := json.NewDecoder(r.Body)

	decoder.DisallowUnknownFields()

	err := decoder.Decode(&request)

	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_BODY",
			"Invalid body",
		)
		return
	}

	if strings.TrimSpace(request.Content) == "" {
		WriteError(
			w,
			http.StatusBadRequest,
			"CONTENT_REQUIRED",
			"Content is required",
		)
		return
	}

	content := strings.TrimSpace(request.Content)

	post := services.CreatePost(content)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(post)
}
