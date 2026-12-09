package handlers

import (
	"encoding/json"
	"git2post/internal/services"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserHandler struct{
	Pool *pgxpool.Pool
}

func (h UserHandler) GetUsers (w http.ResponseWriter, r *http.Request){
	users, err := services.GetUsers(r.Context(), h.Pool)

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

	user, err := services.GetUser(r.Context(),h.Pool, id)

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