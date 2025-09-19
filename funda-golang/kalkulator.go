// 8. Simple Calculator
// Buatlah program kalkulator sederhana
// yang dapat melakukan operasi penjumlahan, pengurangan, perkalian, dan pembagian.
package main

import "fmt"

func tambah(a, b int) int {
    return a + b
}

func kurang(a, b int) int {
    return a - b
}

func kali(a, b int) int {
    return a * b
}

func bagi(a, b int) int {
    return a / b
}

func main() {
    var a, b, pilihan int

    fmt.Print("Masukkan angka pertama: ")
    fmt.Scan(&a)
    fmt.Print("Masukkan angka kedua: ")
    fmt.Scan(&b)

    fmt.Println("Pilih operasi: 1.Tambah	 2.Kurang	 	3.Kali		4.Bagi")
    fmt.Scan(&pilihan)

    switch pilihan {
    case 1:
        fmt.Println("Hasil:", tambah(a, b))
    case 2:
        fmt.Println("Hasil:", kurang(a, b))
    case 3:
        fmt.Println("Hasil:", kali(a, b))
    case 4:
        fmt.Println("Hasil:", bagi(a, b))
    default:
        fmt.Println("Pilihan tidak valid")
    }
}