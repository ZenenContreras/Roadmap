// configuracion y arranque

package main

import (
	"context"
	"git2post/internal/database"
	"git2post/internal/handlers"
	"log"
	"net/http"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()

	if err != nil {
		log.Println("No .env file configured yet")
	}

	ctx := context.Background()

	pool, err := database.NewPostgresPool(ctx)

	if err != nil{
		log.Fatal(err)
	}

	defer pool.Close()

	userHandler := handlers.UserHandler{
		Pool: pool,
	}

	mux := http.NewServeMux()


	mux.HandleFunc("GET /users", userHandler.GetUsers)
	mux.HandleFunc("GET /users/{id}", userHandler.GetUserById)
	mux.HandleFunc("POST /users", userHandler.CreateUser)
	mux.HandleFunc("DELETE /users/{id}", userHandler.DeleteUser)

	mux.HandleFunc("GET /posts", handlers.GetPostsHandler)
	mux.HandleFunc("POST /posts", handlers.CreatePost)
	mux.HandleFunc("GET /posts/{id}", handlers.GetPost)
	mux.HandleFunc("DELETE /posts/{id}", handlers.DeletePost)

	log.Print("Server running at localhost:8000")

	http.ListenAndServe(":8000", mux)

}
