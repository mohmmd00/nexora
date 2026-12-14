package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	router := chi.NewRouter()

	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "Nexora is healthy")
	})

	fmt.Println("Nexora API listening on :8080")

	if err := http.ListenAndServe(":8080", router); err != nil {
		fmt.Printf("Server failed: %v\n", err)
	}
}
