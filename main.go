package main

import (
	"go-backend/cmd"
	"net/http"
)

// get products

// create products

func handleCors(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}

func hanndlePreflight(w http.ResponseWriter, r *http.Request) {

	if r.Method == "OPTIONS" {
		w.WriteHeader(200)
		return
	}
}

func main() {
	cmd.Server()
}

func corsMiddleware(next http.Handler) http.Handler {
	handleCors := func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Habib")
		w.Header().Set("Content-Type", "application/json")

		next.ServeHTTP(w, r)
		// getProducts()
	}

	handler := http.HandlerFunc(handleCors)

	return handler
}
