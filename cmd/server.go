package cmd

import (
	"fmt"
	"go-backend/handlers"
	"go-backend/middleware"
	"net/http"
)

func Server() {

	// manager := middleware.NewManager()
	// manager.Use(middleware.LoggerMiddleware())

	mux := http.NewServeMux()

	globalRouter := middleware.CorsWithPreflight(mux)

	mux.Handle("GET /products", http.HandlerFunc(handlers.GetProduct))
	mux.Handle("GET /products/{id}", http.HandlerFunc(handlers.GetProductById))
	mux.Handle("POST /products", http.HandlerFunc(handlers.CreateProduct))

	fmt.Println("Server running on :8080")
	err := http.ListenAndServe(":8080", globalRouter)
	if err != nil {
		fmt.Println("Error starting the server", err)
	}
}
