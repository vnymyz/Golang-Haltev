package main

import (
	"fmt"
	"net/http"

	"intro-to-web/handler" // sesuai nama module di go.mod
)

// Fungsi utama yang akan dijalankan pertama kali saat program dijalankan
func main() {
    // Menangani request ke root "/" dengan fungsi HomeHandler dari package handler
    http.HandleFunc("/", handler.HomeHandler)
    // Menangani request ke "/about" dengan fungsi AboutHandler dari package handler
    http.HandleFunc("/about", handler.AboutHandler)
    // Menangani request ke "/api" dengan fungsi APIHandler dari package handler
    http.HandleFunc("/api", handler.APIHandler)

    // Menampilkan pesan bahwa server berjalan di localhost:8080
    fmt.Println("Server running at http://localhost:8080")
    // Menjalankan server HTTP pada port 8080
    http.ListenAndServe(":8080", nil)
}
