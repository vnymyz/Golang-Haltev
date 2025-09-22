// 6. Looping
package main // modul main golang. modul buat jalanin kode

import "fmt" // import package fmt buat input output

func main() { // fungsi utama, tempat program mulai dieksekusi
    // perulangan dimulai dari 1, dimana jika i kurang dari sama dengan 20, i akan bertambah 1 setiap iterasi
    for i := 1; i <= 20; i++ { // looping dari 1 sampai 10
        fmt.Println(i) // print nilai i
    }
}