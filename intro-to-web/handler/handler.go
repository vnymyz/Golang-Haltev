// Handler itu mirip seperti controller
package handler

import (
	"encoding/json" // Package untuk encoding dan decoding data JSON
	"fmt"           // Package untuk format I/O
	"net/http"      // Package untuk HTTP client dan server
)

// Home
// HomeHandler adalah handler untuk endpoint Home.
// Fungsi ini akan menampilkan teks "Ini halaman Home" pada response.
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Ini halaman Home")
}

// About
// AboutHandler adalah handler untuk endpoint About.
// Fungsi ini akan menampilkan teks "Ini halaman About - dibuat dengan Go" pada response.
func AboutHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Ini halaman About - dibuat dengan Go")
}

// API
// Response adalah struct yang digunakan untuk response JSON pada APIHandler.
// Memiliki dua field: Status dan Message yang akan di-encode ke JSON.
type Response struct {
	Status  string `json:"status"`  // Status response, akan di-encode sebagai "status" di JSON
	Message string `json:"message"` // Pesan response, akan di-encode sebagai "message" di JSON
}

// APIHandler adalah handler untuk endpoint API.
// Fungsi ini akan mengirimkan response JSON berisi status dan message.
func APIHandler(w http.ResponseWriter, r *http.Request) {
	data := Response{
		Status:  "success",           // Nilai status response
		Message: "API Go berjalan!",  // Nilai message response
	}

	w.Header().Set("Content-Type", "application/json") // Set header response menjadi JSON
	json.NewEncoder(w).Encode(data)                    // Encode struct Response ke JSON dan kirim ke client
}