package handlers

import (
	"encoding/json"
	"errors"
	"git2post/internal/models"
	"git2post/internal/services"
	"log"
	"net/http"
	"strconv"
)

type UserHandler struct{
	service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
    return &UserHandler{service: service}
}

func (h UserHandler) GetUsers (w http.ResponseWriter, r *http.Request){
	users, err := h.service.GetUsers(r.Context(),)

	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"INTERNAL_ERROR",
			"Could not retrieve the users",
		)
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(users)
}

func (h UserHandler) GetUserById (w http.ResponseWriter, r *http.Request) {

	idText := r.PathValue("id")

	id, err := strconv.Atoi(idText)

	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PATH_VALUE",
			"Invalid Path value",
		)
		return
	}

	user, err := h.service.GetUser(r.Context(), id)

	if err != nil {
		WriteError(
			w,
			http.StatusNotFound,
			"NOT_FOUND",
			"User Not Found",
		)
		return
	}


	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	json.NewEncoder(w).Encode(user)

}

func (h UserHandler) CreateUser (w http.ResponseWriter, r *http.Request){
	var user models.Users

	err := json.NewDecoder(r.Body).Decode(&user)

	if err != nil {
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_BODY",
			"Invalid json body",
		)
		return
	}

	createdUser, err := h.service.CreateUser(
		r.Context(),
		user, 
	)

	if err != nil {
		WriteError(
			w,
			http.StatusInternalServerError,
			"CREATED_FAILED",
			"There was an error creating the user",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(createdUser)
}

func (h UserHandler) DeleteUser (w http.ResponseWriter, r *http.Request) {

	idText := r.PathValue("id")

	id, err := strconv.Atoi(idText)

	if err != nil || id <= 0{
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PATH_VALUE",
			"Invalid Path value",
		)
		return
	}

	err = h.service.DeleteUser(
		r.Context(),
		id,)

	if err != nil {
        if errors.Is(err, services.ErrUserNotFound) {
            WriteError(
                w,
                http.StatusNotFound,
                "NOT_FOUND",
                "User not found",
            )
            return
        }

        log.Printf("Error deleting user: %v", err)

        WriteError(
            w,
            http.StatusInternalServerError,
            "INTERNAL_ERROR",
            "An unexpected error occurred",
        )
        return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}