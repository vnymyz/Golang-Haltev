// 7. Functions
// Functions digunakan untuk mengelompokkan kode yang dapat digunakan kembali.
// Fungsi dapat menerima parameter dan mengembalikan nilai.
package main

import "fmt"

func add(a int, b int) int {
    return a + b
}

func main() {
    hasil := add(5, 7)
    fmt.Println("Hasil penjumlahan:", hasil)
}
