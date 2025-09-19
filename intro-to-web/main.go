package main

import (
	"fmt"
	"net/http"

	"intro-to-web/handler" // sesuai nama module di go.mod
)

func main() {
    http.HandleFunc("/", handler.HomeHandler)
    http.HandleFunc("/about", handler.AboutHandler)
    http.HandleFunc("/api", handler.APIHandler)

    fmt.Println("Server running at http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
