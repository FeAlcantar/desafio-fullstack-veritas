package main

import (
	"log"
	"net/http"

	"desafio-fullstack-veritas/backend/handlers"
	"desafio-fullstack-veritas/backend/storage"
)

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func main() {
	store := storage.NewMemoryStore()
	taskHandler := handlers.NewTaskHandler(store)

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", withCORS(taskHandler.Tasks))
	mux.HandleFunc("/tasks/", withCORS(taskHandler.TaskByID))

	log.Println("servidor rodando em http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}