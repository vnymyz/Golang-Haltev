// 5. Control Flow
// Control flow digunakan untuk mengatur alur eksekusi program.
// Contoh control flow yang umum digunakan adalah if-else dan switch-case.
package main // modul main golang. modul buat jalanin kode

import "fmt" // import package fmt buat input output

func main() { // fungsi utama, tempat program mulai dieksekusi

    var angka int // deklarasi variabel angka bertipe int
    fmt.Print("Masukkan angka: ") // print tanpa newline
    fmt.Scan(&angka) // scan input dari user dan simpan di variabel angka

    // If else
    // % Modulus
    // == "hasilnya"
    if angka%2 == 0 { // jika angka dibagi 2 itu habis atau = 0 berarti dia itu genap
        fmt.Println("Genap")
    } else { // jika tidak habis dibagi 2 berarti dia itu ganjil
        fmt.Println("Ganjil")
    }

    // Switch Case
    switch angka {
    case 1: // jika angka = 1 yang diinput
        fmt.Println("Satu") // print Satu
    case 2: // jika angka = 2 yang diinput
        fmt.Println("Dua") // print Dua
    default: // jika angka yang diinput bukan 1 atau 2
        fmt.Println("Bukan satu atau dua") // print Bukan satu atau dua
    }
}
