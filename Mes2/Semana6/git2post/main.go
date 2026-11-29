// configuracion y arranque

import (
	"net/http"
)

func main () {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /posts", getPostsHandler)

	http.ListenAndServe(":8000", mux)

}