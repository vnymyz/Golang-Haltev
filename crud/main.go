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
	// Inisialisasi file data.json jika belum ada, untuk menyimpan data buku
	storage.InitFile()

	// Load data ke memory
	// Memuat data buku dari file data.json ke variabel Books di package handlers
	handlers.Books = storage.LoadData()

	// Routing
	// Membuat router baru menggunakan gorilla/mux
	r := mux.NewRouter()

	// Menangani request GET ke root "/"
	r.HandleFunc("/", handlers.IndexHandler).Methods("GET")
	// Menangani request GET untuk mendapatkan semua buku
	r.HandleFunc("/books", handlers.GetBooks).Methods("GET")
	// Menangani request GET untuk mendapatkan detail buku berdasarkan id
	r.HandleFunc("/books/{id}", handlers.GetBook).Methods("GET")
	// Menangani request POST untuk menambah buku baru
	r.HandleFunc("/books", handlers.CreateBook).Methods("POST")
	// Menangani request PUT untuk mengupdate data buku berdasarkan id
	r.HandleFunc("/books/{id}", handlers.UpdateBook).Methods("PUT")
	// Menangani request DELETE untuk menghapus buku berdasarkan id
	r.HandleFunc("/books/{id}", handlers.DeleteBook).Methods("DELETE")

	// Menampilkan pesan bahwa server berjalan di localhost:8080
	fmt.Println("Server running at http://localhost:8080")
	// Menjalankan server HTTP pada port 8080 dengan router yang sudah dibuat
	http.ListenAndServe(":8080", r)
}
