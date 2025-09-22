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

// Slice global untuk menyimpan data buku
var Books []models.Book

// Index Handler
// Handler untuk endpoint utama, hanya menampilkan pesan selamat datang
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to CRUD API with JSON 🚀")
}

// GET semua buku
// Mengembalikan seluruh data buku dalam bentuk JSON
func GetBooks(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(Books)
}

// GET buku by ID
// Mengambil data buku berdasarkan ID dari parameter URL
func GetBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r) // Mengambil parameter dari URL
	id, _ := strconv.Atoi(params["id"]) // Konversi ID ke integer
	for _, item := range Books { // Iterasi semua buku
		if item.ID == id { // Jika ID cocok
			json.NewEncoder(w).Encode(item) // Kirim data buku
			return
		}
	}
	http.NotFound(w, r) // Jika tidak ditemukan, kirim 404
}

// CREATE buku baru
// Membuat data buku baru dari request body dan menambahkannya ke slice Books
func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	_ = json.NewDecoder(r.Body).Decode(&book) // Decode JSON dari body ke struct Book
	book.ID = len(Books) + 1 // Set ID buku baru
	Books = append(Books, book) // Tambahkan ke slice Books
	storage.SaveData(Books) // Simpan data ke storage
	json.NewEncoder(w).Encode(book) // Kirim data buku yang baru dibuat
}

// UPDATE buku by ID
// Memperbarui data buku berdasarkan ID dari parameter URL
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r) // Ambil parameter dari URL
	id, _ := strconv.Atoi(params["id"]) // Konversi ID ke integer

	for i, item := range Books { // Iterasi semua buku
		if item.ID == id { // Jika ID cocok
			_ = json.NewDecoder(r.Body).Decode(&Books[i]) // Update data buku
			Books[i].ID = id // Pastikan ID tetap sama
			storage.SaveData(Books) // Simpan data ke storage
			json.NewEncoder(w).Encode(Books[i]) // Kirim data buku yang sudah diupdate
			return
		}
	}
	http.NotFound(w, r) // Jika tidak ditemukan, kirim 404
}

// DELETE buku by ID
// Menghapus data buku berdasarkan ID dari parameter URL
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r) // Ambil parameter dari URL
	id, _ := strconv.Atoi(params["id"]) // Konversi ID ke integer

	for i, item := range Books { // Iterasi semua buku
		if item.ID == id { // Jika ID cocok
			Books = append(Books[:i], Books[i+1:]...) // Hapus buku dari slice
			storage.SaveData(Books) // Simpan data ke storage
			json.NewEncoder(w).Encode(Books) // Kirim data buku yang tersisa
			return
		}
	}
	http.NotFound(w, r) // Jika tidak ditemukan, kirim 404
}
