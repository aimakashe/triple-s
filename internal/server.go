package internal

import (
	"fmt"
	"net/http"
)

func StartServer() {
	mux := http.NewServeMux()
	registerRoutes(mux)

	fmt.Println("Сервер запущен на порту 8080")
	http.ListenAndServe(":8080", mux)
}
