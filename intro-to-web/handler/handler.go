package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Home
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Ini halaman Home")
}

// About
func AboutHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Ini halaman About - dibuat dengan Go")
}

// API
type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func APIHandler(w http.ResponseWriter, r *http.Request) {
	data := Response{
		Status:  "success",
		Message: "API Go berjalan!",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}