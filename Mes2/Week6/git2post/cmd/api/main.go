// configuracion y arranque

package main

import (
	"git2post/internal/handlers"
	"log"
	"net/http"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /posts", handlers.GetPostsHandler)
	mux.HandleFunc("POST /posts", handlers.CreatePost)
	mux.HandleFunc("GET /posts/{id}", handlers.GetPost)
	mux.HandleFunc("DELETE /posts/{id}", handlers.DeletePost)

	log.Print("Server running at localhost:8000")

	http.ListenAndServe(":8000", mux)

}
