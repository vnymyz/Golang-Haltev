// 5. Control Flow
// Control flow digunakan untuk mengatur alur eksekusi program.
// Contoh control flow yang umum digunakan adalah if-else dan switch-case.
package main

import "fmt"

func main() {
    var angka int
    fmt.Print("Masukkan angka: ")
    fmt.Scan(&angka)

    // If else
    if angka%2 == 0 {
        fmt.Println("Genap")
    } else {
        fmt.Println("Ganjil")
    }

    // Switch
    switch angka {
    case 1:
        fmt.Println("Satu")
    case 2:
        fmt.Println("Dua")
    default:
        fmt.Println("Bukan satu atau dua")
    }
}
