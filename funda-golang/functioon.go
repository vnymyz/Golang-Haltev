// 7. Functions
// Functions digunakan untuk mengelompokkan kode yang dapat digunakan kembali.
// Fungsi dapat menerima parameter dan mengembalikan nilai.
package main // modul main golang. modul buat jalanin kode

import "fmt" // import package fmt buat input output

func add(a int, b int) int { // fungsi add dengan parameter a dan b bertipe int, mengembalikan nilai bertipe int
    return a + b // mengembalikan hasil penjumlahan a dan b
} // tutup fungsi add

func main() { // fungsi utama, tempat program mulai dieksekusi
    hasil := add(5, 7) // panggil fungsi add dengan argumen 5 dan 7, simpan hasilnya di variabel hasil
    fmt.Println("Hasil penjumlahan:", hasil) // print hasil penjumlahan
}
