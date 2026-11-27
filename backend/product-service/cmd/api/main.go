package main

import (
	"e-commerce/product-service/internal/config"
	"e-commerce/product-service/internal/database"
	"e-commerce/product-service/internal/handler"
	"e-commerce/product-service/internal/repository"
	"e-commerce/product-service/internal/service"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/joho/godotenv"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := HealthResponse{
		Status:  "success",
		Message: "Product Service is running",
	}
	json.NewEncoder(w).Encode(response)
}

func main() {

	//load env variables
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	// load db config
	cfg := config.LoadDBConfig()

	// create db connection
	pool, err := database.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("Unable to connect to PostgrSQL: %v\n", err)
	}
	// close the pool when the application exits
	defer pool.Close()

	http.HandleFunc("/health", healthHandler)

	// create repository, service, and handler
	productRepo := repository.NewProductRepository(pool)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	http.HandleFunc("GET /api/v1/products", productHandler.GetProductsWithPagination)
	http.HandleFunc("GET /api/v1/products/{id}",productHandler.GetProductByID,)
	http.HandleFunc("POST /api/v1/product", productHandler.CreateProduct)
	http.HandleFunc("PUT /api/v1/products/{id}",productHandler.UpdateProduct)
	http.HandleFunc("DELETE /api/v1/products/{id}",productHandler.DeleteProduct)

	// start server
	server := &http.Server{
		Addr:         ":8081",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Product Service running on port 8081")

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}

}
