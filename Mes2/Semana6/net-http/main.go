package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type ErrorResponse struct {
	Error string `json:"error"`
	Status int `json:"status"`
}

func exampleHandler(w http.ResponseWriter, r *http.Request) {
	// r es la peticion que se recibe
	/*
		r.Method
		r.URL.Path
		r.Header
		r.Body
	*/

	fmt.Println(r.Method)
	fmt.Println(r.URL.Path)

	// w -> mecanismo para escribir la respuesta

	/*
		Headers
		status code
		Body
	*/

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"Hello"}`))
}

/*
Código	- Significado		- Cuándo utilizarlo
200	- OK	 				- Operación exitosa
201	- Created				- Recurso creado
204	- No Content			- Operación exitosa sin body
400	- Bad Request			- Solicitud inválida
401	- Unauthorized			- Falta autenticación válida
403	- Forbidden				- No tiene permisos
404	- Not Found				- Recurso inexistente
405	- Method Not Allowed 	- Método no permitido
500	- Internal Server Error	- Error interno del servidor

*/

type HelloResponse struct {
	Message string `json:"message"`
	
}

func helloHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type" , "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed) 

		json.NewEncoder(w).Encode(
			ErrorResponse{
				Error: "Method not allowed", 
				Status: 405,
			},
		)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := HelloResponse{Message: "Hello from the /hello endpoint"}

	json.NewEncoder(w).Encode(response)
}

type healthResponse struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.Method)
	fmt.Println(r.URL.Path)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := healthResponse{Status: "OK"}

	json.NewEncoder(w).Encode(response)

}

type greetResponse struct {
	Message string `json:"message"`
}

func greetHandler(w http.ResponseWriter, r *http.Request) {

	fmt.Println(r.Method)
	fmt.Println(r.URL.Path)

	name := r.URL.Query().Get("name")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	var response greetResponse

	if name == "" {
		name = "Developer"
	}

	response = greetResponse{Message: "Hello, " + name}

	json.NewEncoder(w).Encode(response)

}

type EchoRequest struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Active  bool   `json:"active"`
}

func echoHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	fmt.Println(r.Method)
	fmt.Println(r.URL.Path)

	var request EchoRequest

	decoder := json.NewDecoder(r.Body) // crear el  decoder

	decoder.DisallowUnknownFields() // ignorar los campos que no son conocidos si coloca otro campo entonces le sale bad request

	err := decoder.Decode(&request)

	if err != nil {
		http.Error(
			w,
			"message: Body invalid",
			http.StatusBadRequest,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(request)
}

type PostHandler struct {
	ID int `json:"id"`
}

func getPostHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Invalid method",
			http.StatusMethodNotAllowed,
		)
		return
	}

	idText := r.PathValue("id")

	id, err := strconv.Atoi(idText)

	if err != nil || id <= 0 {
		http.Error(
			w,
			"Invalid id value",
			http.StatusBadRequest,
		)
		return
	}
	response := PostHandler{ID: id}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response)

}

func main() {

	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/greet", greetHandler)
	http.HandleFunc("/echo", echoHandler)
	http.HandleFunc("/posts/{id}", getPostHandler)

	fmt.Println("Welcome to Go server, http://localhost:8000")

	http.ListenAndServe(":8000", nil)

}
