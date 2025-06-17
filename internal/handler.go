package internal

import (
	"fmt"
	"net/http"
)

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", homeHandler)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Сервер работает")
}
