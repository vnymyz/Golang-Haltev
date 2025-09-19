package storage

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"

	"crud/models"
)

const fileName = "data.json"

// Load data dari file JSON
func LoadData() []models.Book {
	file, err := ioutil.ReadFile(fileName)
	if err != nil {
		fmt.Println("File belum ada, buat baru...")
		return []models.Book{}
	}
	var books []models.Book
	json.Unmarshal(file, &books)
	return books
}

// Save data ke file JSON
func SaveData(books []models.Book) {
	data, _ := json.MarshalIndent(books, "", "  ")
	_ = ioutil.WriteFile(fileName, data, 0644)
}

// Pastikan file ada
func InitFile() {
	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		_ = ioutil.WriteFile(fileName, []byte("[]"), 0644)
	}
}