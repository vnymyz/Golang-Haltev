// 8. Simple Calculator
// Buatlah program kalkulator sederhana
// yang dapat melakukan operasi penjumlahan, pengurangan, perkalian, dan pembagian.
package main // modul main golang. modul buat jalanin kode

import "fmt" // import package fmt buat input output

func tambah(a, b int) int { // fungsi tambah dengan parameter a dan b bertipe int, mengembalikan nilai bertipe int
    return a + b // mengembalikan hasil penjumlahan a dan b
}

func kurang(a, b int) int { // fungsi kurang dengan parameter a dan b bertipe int, mengembalikan nilai bertipe int
    return a - b // mengembalikan hasil pengurangan a dan b
}

func kali(a, b int) int { // fungsi kali dengan parameter a dan b bertipe int, mengembalikan nilai bertipe int
    return a * b // mengembalikan hasil perkalian a dan b
}

func bagi(a, b int) int { // fungsi bagi dengan parameter a dan b bertipe int, mengembalikan nilai bertipe int
    return a / b // mengembalikan hasil pembagian a dan b
}

func main() { // fungsi utama, tempat program mulai dieksekusi
    var a, b, pilihan int // deklarasi variabel a, b, pilihan bertipe int

    fmt.Print("Masukkan angka pertama: ") // print tanpa newline
    fmt.Scan(&a) // scan input dari user dan simpan di variabel a
    fmt.Print("Masukkan angka kedua: ") // print tanpa newline
    fmt.Scan(&b) // scan input dari user dan simpan di variabel b

    fmt.Println("Pilih operasi: 1.Tambah	 2.Kurang	 	3.Kali		4.Bagi") // print pilihan operasi
    fmt.Scan(&pilihan) // scan input dari user dan simpan di variabel pilihan

    switch pilihan { // switch case untuk memilih operasi berdasarkan input user
    case 1: // jika pilihan = 1
        fmt.Println("Hasil:", tambah(a, b)) // panggil fungsi tambah dan print hasilnya
    case 2: // jika pilihan = 2
        fmt.Println("Hasil:", kurang(a, b)) // panggil fungsi kurang dan print hasilnya
    case 3: // jika pilihan = 3
        fmt.Println("Hasil:", kali(a, b)) // panggil fungsi kali dan print hasilnya
    case 4: // jika pilihan = 4
        fmt.Println("Hasil:", bagi(a, b)) // panggil fungsi bagi dan print hasilnya
    default: // jika pilihan bukan 1, 2, 3, atau 4 
        fmt.Println("Pilihan tidak valid") // print pesan pilihan tidak valid
    }
}