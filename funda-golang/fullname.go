// 4. Program untuk membaca nama lengkap dan umur dari input pengguna, lalu menampilkan pesan sapaan.
package main // modul main golang. modul buat jalanin kode

import ( // import package fmt buat input output
	"bufio"   // package buat baca input dengan spasi
	"fmt"     // package buat input output
	"os"      // package buat akses os
	"strings" // package buat manipulasi string
)

func main() { // fungsi utama, tempat program mulai dieksekusi
    reader := bufio.NewReader(os.Stdin) // buat baca input dengan spasi

    fmt.Print("Masukkan nama lengkap: ") // print tanpa newline
    nama, _ := reader.ReadString('\n') // baca sampai enter
    nama = strings.TrimSpace(nama) // hapus newline di akhir

    var umur int // deklarasi variabel umur bertipe int
    fmt.Print("Masukkan umur: ") // print tanpa newline
    fmt.Scan(&umur) // scan input dari user dan simpan di variabel umur

    fmt.Printf("Halo %s, umur kamu %d tahun.\n", nama, umur) // format output dengan variabel
}
