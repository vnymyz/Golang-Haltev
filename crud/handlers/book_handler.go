package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"crud/models"
	"crud/storage"

	"github.com/gorilla/mux"
)

var Books []models.Book

// Index Handler
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to CRUD API with JSON 🚀")
}


// GET semua buku
func GetBooks(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(Books)
}

// GET buku by ID
func GetBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	for _, item := range Books {
		if item.ID == id {
			json.NewEncoder(w).Encode(item)
			return
		}
	}
	http.NotFound(w, r)
}

// CREATE buku baru
func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	_ = json.NewDecoder(r.Body).Decode(&book)
	book.ID = len(Books) + 1
	Books = append(Books, book)
	storage.SaveData(Books)
	json.NewEncoder(w).Encode(book)
}

// UPDATE buku by ID
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for i, item := range Books {
		if item.ID == id {
			_ = json.NewDecoder(r.Body).Decode(&Books[i])
			Books[i].ID = id
			storage.SaveData(Books)
			json.NewEncoder(w).Encode(Books[i])
			return
		}
	}
	http.NotFound(w, r)
}

// DELETE buku by ID
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for i, item := range Books {
		if item.ID == id {
			Books = append(Books[:i], Books[i+1:]...)
			storage.SaveData(Books)
			json.NewEncoder(w).Encode(Books)
			return
		}
	}
	http.NotFound(w, r)
}
