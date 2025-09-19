package main

import (
	"fmt"
	"net/http"

	"crud/handlers"
	"crud/storage"

	"github.com/gorilla/mux"
)

func main() {
	// Pastikan file data.json ada
	storage.InitFile()

	// Load data ke memory
	handlers.Books = storage.LoadData()

	// Routing
	r := mux.NewRouter()

	r.HandleFunc("/", handlers.IndexHandler).Methods("GET")
	r.HandleFunc("/books", handlers.GetBooks).Methods("GET")
	r.HandleFunc("/books/{id}", handlers.GetBook).Methods("GET")
	r.HandleFunc("/books", handlers.CreateBook).Methods("POST")
	r.HandleFunc("/books/{id}", handlers.UpdateBook).Methods("PUT")
	r.HandleFunc("/books/{id}", handlers.DeleteBook).Methods("DELETE")

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
