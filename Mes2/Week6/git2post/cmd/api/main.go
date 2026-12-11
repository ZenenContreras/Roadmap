// configuracion y arranque

package main

import (
	"context"
	"git2post/internal/database"
	"git2post/internal/handlers"
	"git2post/internal/repositories"
	"git2post/internal/services"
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

	userRepo := repositories.NewUserRepository(pool)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	postHandler := handlers.PostHandler{
		Pool: pool,
	}

	mux := http.NewServeMux()


	mux.HandleFunc("GET /users", userHandler.GetUsers)
	mux.HandleFunc("GET /users/{id}", userHandler.GetUserById)
	mux.HandleFunc("GET /users/{id}/posts", postHandler.GetPostByUserId)
	mux.HandleFunc("POST /users", userHandler.CreateUser)
	mux.HandleFunc("DELETE /users/{id}", userHandler.DeleteUser)

	mux.HandleFunc("GET /posts", postHandler.GetPosts)
	mux.HandleFunc("GET /posts/{id}", postHandler.GetPostByID)
	mux.HandleFunc("POST /posts", postHandler.CreatePost)
	mux.HandleFunc("DELETE /posts/{id}", postHandler.DeletePost)

	log.Print("Server running at localhost:8000")

	http.ListenAndServe(":8000", mux)

}
