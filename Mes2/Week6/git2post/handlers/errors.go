package handlers

import (
	"encoding/json"
	"net/http"
	"time"
)

type ApiError struct {
	Status    int    `json:"status"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

func WriteError(w http.ResponseWriter, status int, code string, message string) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	apiError := ApiError{
		Status:    status,
		Message:   message,
		Code:      code,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	json.NewEncoder(w).Encode(apiError)

}
