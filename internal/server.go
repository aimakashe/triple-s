package internal

import (
	"net/http"
)

func InitServer(dataDir string) http.Handler {
	mux := http.NewServeMux()

	// Пример: заглушка
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Triple-S storage server is running"))
	})

	// Добавим маршруты позже
	return mux
}
