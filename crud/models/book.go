package models // Mendefinisikan package bernama 'models'

// Book adalah struct yang merepresentasikan data buku
type Book struct {
	ID     int    `json:"id"`     // ID adalah field bertipe integer sebagai identitas unik buku, akan di-encode sebagai 'id' pada JSON
	Title  string `json:"title"`  // Title adalah field bertipe string untuk judul buku, akan di-encode sebagai 'title' pada JSON
	Author string `json:"author"` // Author adalah field bertipe string untuk nama penulis buku, akan di-encode sebagai 'author' pada JSON
}