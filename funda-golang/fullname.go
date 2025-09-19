// 4. Program untuk membaca nama lengkap dan umur dari input pengguna, lalu menampilkan pesan sapaan.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Masukkan nama lengkap: ")
    nama, _ := reader.ReadString('\n') // baca sampai enter
    nama = strings.TrimSpace(nama)

    var umur int
    fmt.Print("Masukkan umur: ")
    fmt.Scan(&umur)

    fmt.Printf("Halo %s, umur kamu %d tahun.\n", nama, umur)
}
