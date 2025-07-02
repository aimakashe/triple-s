package internal

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

func InitServer(dataDir string) http.Handler {
	mux := http.NewServeMux()

	// Проверка состояния сервера
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Получение списка бакетов и создание нового
	mux.HandleFunc("/buckets", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			files, err := os.ReadDir(dataDir)
			if err != nil {
				http.Error(w, "Cannot read data directory", http.StatusInternalServerError)
				return
			}

			var buckets []string
			for _, file := range files {
				if file.IsDir() {
					buckets = append(buckets, file.Name())
				}
			}
			json.NewEncoder(w).Encode(buckets)

		case "POST":
			bucket := r.URL.Query().Get("name")
			if bucket == "" {
				http.Error(w, "Missing ?name= parameter", http.StatusBadRequest)
				return
			}
			path := filepath.Join(dataDir, bucket)
			err := os.MkdirAll(path, 0755)
			if err != nil {
				http.Error(w, "Failed to create bucket", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, "Bucket %s created", bucket)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Triple-S storage server is running")

	// Загрузка объекта в бакет
	mux.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Получаем параметры bucket и objectName
		bucket := r.FormValue("bucket")
		objectName := r.FormValue("objectName")

		if bucket == "" || objectName == "" {
			http.Error(w, "Missing bucket or objectName", http.StatusBadRequest)
			return
		}

		// Получаем файл
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Failed to get file: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()

		// Проверка, существует ли бакет
		bucketPath := filepath.Join(dataDir, bucket)
		if _, err := os.Stat(bucketPath); os.IsNotExist(err) {
			http.Error(w, "Bucket does not exist", http.StatusBadRequest)
			return
		}

		// Сохраняем файл в нужный путь
		dstPath := filepath.Join(bucketPath, objectName)
		dst, err := os.Create(dstPath)
		if err != nil {
			http.Error(w, "Failed to save file: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		_, err = dst.ReadFrom(file)
		if err != nil {
			http.Error(w, "Failed to write file: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, "File %s uploaded to bucket %s", header.Filename, bucket)
	})

	return mux
}
