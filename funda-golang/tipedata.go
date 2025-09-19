// 2. Tipe Data, Variabel, dan Konstanta
package main

import "fmt"

func main() {
    // Cara 1: pakai var
    var nama string = "Vanya"
    var umur int = 23

    // Cara 2: pakai short declaration
    kota := "Jakarta"

    const negara = "Indonesia"

    fmt.Println("Nama:", nama)
    fmt.Println("Umur:", umur)
    fmt.Println("Kota:", kota)
    fmt.Println("Negara:", negara)
}