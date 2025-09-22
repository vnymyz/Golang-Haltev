// 3. Input dan Output
package main // modul main golang. modul buat jalanin kode

import "fmt" // import package fmt buat input output

// fungsi utama, tempat program mulai dieksekusi
func main() {
    var nama string // deklarasi variabel nama bertipe string
    var umur int // deklarasi variabel umur bertipe int

    fmt.Print("Masukkan nama: ") // print tanpa newline
    fmt.Scan(&nama) // scan input dari user dan simpan di variabel nama

    fmt.Print("Masukkan umur: ") // print tanpa newline
    fmt.Scan(&umur) // scan input dari user dan simpan di variabel umur

    fmt.Printf("Halo %s, umur kamu %d tahun.\n", nama, umur) // format output dengan variabel

    fmt.Print("Program Selesai") // print tanpa newline
}
