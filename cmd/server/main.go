package main

import (
	"fmt"
	"log"
	"net/http"
	"new_crud/internal/handlers"
	"new_crud/internal/middleware"
	"new_crud/internal/storage"

	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found")
	}
	connStr := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)
	pgStorage, err := storage.NewPostgresStorage(connStr)
	if err != nil {
		log.Fatal("не получилось подлкючиться к дата базе", err)
	}
	defer pgStorage.Close()

	itemsHandler := handlers.NewItemHandlerWithStorage(pgStorage)
	authHandler := handlers.NewAuthHandler(pgStorage)
	http.HandleFunc("/register", authHandler.Register)
	http.HandleFunc("/login", authHandler.Login)

	http.HandleFunc("/items", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			itemsHandler.GetAllWithFilters(w, r)
		case http.MethodPost:
			itemsHandler.CreateItem(w, r)

		}

	}))
	http.HandleFunc("/items/", middleware.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			itemsHandler.GetItemByID(w, r)

		case http.MethodPut:
			itemsHandler.UpdateItem(w, r)

		case http.MethodDelete:
			itemsHandler.DeleteItem(w, r)
		}

	}))

	log.Println("Server starting on :8080")

	err = http.ListenAndServe(":8080", nil)

	if err != nil {
		log.Fatal(err)
	}

}
